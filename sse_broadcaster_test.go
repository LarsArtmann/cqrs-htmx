package cqrshtmx_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"

	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/go-sse"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SSE Broadcaster and Integration", func() {
	Describe("Broadcaster", func() {
		It("starts with zero subscribers", func() {
			b := cqrshtmx.NewBroadcaster()
			Expect(b.SubscriberCount()).To(Equal(0))
		})

		It("adds subscribers via Subscribe", func() {
			b := cqrshtmx.NewBroadcaster()

			ch := b.Subscribe()
			defer b.Unsubscribe(ch)

			Expect(b.SubscriberCount()).To(Equal(1))
		})

		It("tracks multiple subscribers", func() {
			b := cqrshtmx.NewBroadcaster()
			ch1 := b.Subscribe()
			ch2 := b.Subscribe()
			ch3 := b.Subscribe()

			Expect(b.SubscriberCount()).To(Equal(3))

			b.Unsubscribe(ch1)
			Expect(b.SubscriberCount()).To(Equal(2))

			b.Unsubscribe(ch2)
			b.Unsubscribe(ch3)
			Expect(b.SubscriberCount()).To(Equal(0))
		})

		It("broadcasts events to all subscribers", func() {
			b := cqrshtmx.NewBroadcaster()
			ch1 := b.Subscribe()

			ch2 := b.Subscribe()
			defer b.Unsubscribe(ch1)
			defer b.Unsubscribe(ch2)

			event := sse.Event{Event: eventUpdate, Data: "<div>new</div>"}
			b.Broadcast(event)

			Expect(<-ch1).To(Equal(event))
			Expect(<-ch2).To(Equal(event))
		})

		It("closes the channel on unsubscribe", func() {
			b := cqrshtmx.NewBroadcaster()
			ch := b.Subscribe()
			b.Unsubscribe(ch)
			_, ok := <-ch
			Expect(ok).To(BeFalse())
		})

		It("sends the retry hint before the connected event", func() {
			b := cqrshtmx.NewBroadcaster()
			defer b.Close()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			req := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(ctx)
			rec := httptest.NewRecorder()

			done := make(chan struct{})

			go func() {
				b.ServeSSE(rec, req)
				close(done)
			}()

			// Wait until the handler has subscribed: the retry hint and the
			// connected event are written unconditionally after Subscribe
			// and before the pump blocks, so registration is the condition
			// that both frames are in the recorder (reading rec.Body before
			// <-done would race the handler goroutine).
			Eventually(func() int { return b.SubscriberCount() }).Should(Equal(1))
			cancel()
			<-done

			Expect(rec.Body.String()).To(HavePrefix("retry: 5000\n\n"))
			Expect(rec.Body.String()).To(ContainSubstring("connected"))
		})

		It("handles unsubscribe of unknown channel gracefully", func() {
			b := cqrshtmx.NewBroadcaster()
			ch := make(chan sse.Event)

			Expect(func() { b.Unsubscribe(ch) }).NotTo(Panic())
			Expect(b.SubscriberCount()).To(Equal(0))
		})

		It("drops events for slow subscribers", func() {
			b := cqrshtmx.NewBroadcaster()

			ch := b.Subscribe()
			defer b.Unsubscribe(ch)

			// The buffer is 64; send 65 events to overflow
			for i := range 65 {
				b.Broadcast(sse.Event{Event: "e", Data: string(rune(i))})
			}

			// Should have received 64 (buffer size), lost 1
			received := 0

			for {
				select {
				case <-ch:
					received++
				default:
					goto done
				}
			}

		done:
			Expect(received).To(Equal(64))
		})

		It("is safe for concurrent use", func() {
			b := cqrshtmx.NewBroadcaster()

			var wg sync.WaitGroup

			const goroutines = 10

			channels := make([]<-chan sse.Event, goroutines)

			for i := range goroutines {
				ch := b.Subscribe()
				channels[i] = ch

				wg.Go(func() {
					defer b.Unsubscribe(ch)

					<-ch
				})
			}

			b.Broadcast(sse.Event{Event: "test", Data: "concurrent"})

			Eventually(func() int { return b.SubscriberCount() }).Should(BeNumerically("<=", goroutines))
			wg.Wait()
		})

		It("never panics when unsubscribe races with broadcast", func() {
			// Regression test: Broadcast() must not send on a channel that a
			// concurrent Unsubscribe() has closed. Before the fix, Broadcast
			// snapshotted subscribers under RLock, released it, then iterated —
			// so a close() between release and send panicked. We hammer both
			// paths concurrently across many goroutines and cycles; any
			// send-on-closed-channel would crash the test process.
			b := cqrshtmx.NewBroadcaster()

			stop := make(chan struct{})

			var wg sync.WaitGroup

			// Many concurrent broadcasters maximize the chance of hitting the
			// snapshot-release → send window while a channel is being closed.
			for range 8 {
				wg.Go(func() {
					for {
						select {
						case <-stop:
							return
						default:
							b.Broadcast(sse.Event{Event: "hammer", Data: "x"})
						}
					}
				})
			}

			wg.Go(func() {
				for range 4000 {
					ch := b.Subscribe()
					b.Unsubscribe(ch)
				}

				close(stop)
			})

			wg.Wait()
		})

		It("delivers events in order to a subscriber", func() {
			b := cqrshtmx.NewBroadcaster()

			ch := b.Subscribe()
			defer b.Unsubscribe(ch)

			for i := range 5 {
				b.Broadcast(sse.Event{Event: "seq", Data: string(rune('0' + i))})
			}

			for i := range 5 {
				evt := <-ch
				Expect(evt.Data).To(Equal(string(rune('0' + i))))
			}
		})

		It("fires OnSubscribe hook on subscribe", func() {
			b := cqrshtmx.NewBroadcaster()
			count := 0

			b.OnSubscribe(func() { count++ })

			ch := b.Subscribe()
			defer b.Unsubscribe(ch)

			Expect(count).To(Equal(1))

			ch2 := b.Subscribe()
			defer b.Unsubscribe(ch2)

			Expect(count).To(Equal(2))
		})

		It("fires OnUnsubscribe hook on unsubscribe", func() {
			b := cqrshtmx.NewBroadcaster()
			count := 0

			b.OnUnsubscribe(func() { count++ })

			ch := b.Subscribe()
			b.Unsubscribe(ch)

			Expect(count).To(Equal(1))
		})

		It("does not fire OnUnsubscribe for unknown channel", func() {
			b := cqrshtmx.NewBroadcaster()
			count := 0

			b.OnUnsubscribe(func() { count++ })

			unknown := make(chan sse.Event)
			b.Unsubscribe(unknown)

			Expect(count).To(Equal(0))
		})

		It("fires hooks under concurrent subscribe/unsubscribe race", func() {
			b := cqrshtmx.NewBroadcaster()

			var subCount, unsubCount atomic.Int64

			b.OnSubscribe(func() { subCount.Add(1) })
			b.OnUnsubscribe(func() { unsubCount.Add(1) })

			var wg sync.WaitGroup

			const (
				goroutines = 20
				cycles     = 100
			)

			for range goroutines {
				wg.Go(func() {
					for range cycles {
						ch := b.Subscribe()
						b.Unsubscribe(ch)
					}
				})
			}

			wg.Wait()

			Expect(subCount.Load()).To(Equal(int64(goroutines * cycles)))
			Expect(unsubCount.Load()).To(Equal(int64(goroutines * cycles)))
		})
	})

	Describe("Integration: Broadcaster + SSEStream", func() {
		It("fans out events to SSE streams", func() {
			b := cqrshtmx.NewBroadcaster()

			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/events", nil)
			stream := sse.NewStream(w, r)

			ch := b.Subscribe()

			done := make(chan struct{})
			go func() {
				defer close(done)
				defer b.Unsubscribe(ch)
				defer func() { _ = stream.Close() }()

				for {
					select {
					case <-stream.Context().Done():
						return
					case evt := <-ch:
						if err := stream.Send(evt); err != nil {
							return
						}

						return
					}
				}
			}()

			b.Broadcast(sse.Event{Event: eventTodoCreated, Data: "<li>Buy milk</li>"})

			Eventually(done).Should(BeClosed())

			body := w.Body.String()
			Expect(body).To(Equal("event: todoCreated\ndata: <li>Buy milk</li>\n\n"))
		})
	})

	Describe("Hub accessor and cross-transport sharing", func() {
		It("exposes the underlying sse.Broadcaster via Hub", func() {
			b := cqrshtmx.NewBroadcaster()
			Expect(b.Hub()).NotTo(BeNil())
			Expect(b.Hub()).To(Equal(b.Broadcaster))
		})

		It("wraps an existing sse.Broadcaster via NewBroadcasterFromHub", func() {
			hub := sse.NewBroadcaster[sse.Event]()
			b := cqrshtmx.NewBroadcasterFromHub(hub)
			Expect(b.Hub()).To(Equal(hub))
		})

		It("shares fan-out across wrappers created from the same hub", func() {
			hub := sse.NewBroadcaster[sse.Event]()
			b1 := cqrshtmx.NewBroadcasterFromHub(hub)
			b2 := cqrshtmx.NewBroadcasterFromHub(hub)

			ch := b1.Subscribe()
			defer b1.Unsubscribe(ch)

			evt := sse.Event{Event: "cross", Data: "transport"}
			b2.Broadcast(evt)

			Eventually(ch).Should(Receive(Equal(evt)))
		})

		It("satisfies the deprecated RawBroadcaster interface until v5 removal", func() {
			var iface cqrshtmx.RawBroadcaster = cqrshtmx.NewBroadcaster()
			Expect(iface.Raw()).NotTo(BeNil())
		})

		It("keeps deprecated Raw accessors functional", func() {
			hub := sse.NewBroadcaster[sse.Event]()
			b := cqrshtmx.NewBroadcasterFromRaw(hub)
			Expect(b.Raw()).To(Equal(hub))
		})
	})
})
