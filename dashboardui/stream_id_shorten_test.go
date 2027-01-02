package dashboardui

import (
	"unicode/utf8"

	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/listing/v4"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Specs for shortenStreamID and the stream-id cells (issue #58): ids sharing
// a prefix used to render identically because the dashboard cut from the
// head; the fix keeps the kind prefix and the distinguishing tail.
var _ = Describe("shortenStreamID", func() {
	DescribeTable("shortens ids by keeping the kind prefix and the tail",
		func(idStr string, n int, want string) {
			Expect(shortenStreamID(idStr, n)).To(Equal(want), "shortenStreamID(%q, %d)", idStr, n)
		},
		Entry("fits: unchanged", "01HW8EXAMPLE", 20, "01HW8EXAMPLE"),
		Entry("fits", "profile:wise:4001234567", 24, "profile:wise:4001234567"),
		Entry("kind kept, whole id visible", "profile:wise:4001234567", 20, "profile:...4001234567"),
		Entry("kind kept", "balance:deutschebank:815734", 20, "balance:...815734"),
		Entry("kind kept at 24", "balance:deutschebank:815734", 24, "balance:...815734"),
		Entry("no prefix fits a 12-rune title", "balance:deutschebank:815734", 12, "...815734"),
		Entry("tail from last segment", "balance:wise:01JZK3V8M2QWERTYUIOPASDFGH", 20, "balance:...TYUIOPASDFGH"),
		Entry("tail at list width", "balance:wise:01JZK3V8M2QWERTYUIOPASDFGH", 24, "balance:...QWERTYUIOPASDFGH"),
		Entry("full prefix fits", "balance:wise:01JZK3V8M2QWERTYUIOPASDFGH", 30, "balance:wise:...2QWERTYUIOPASDFGH"),
		Entry("fits at 39", "balance:wise:01JZK3V8M2QWERTYUIOPASDFGH", 39, "balance:wise:01JZK3V8M2QWERTYUIOPASDFGH"),
		Entry("bare ULID: tail only", "01JZK3V8M2QWERTYUIOPASDFGH", 20, "...V8M2QWERTYUIOPASDFGH"),
		Entry("degenerate budget 0", "abc", 0, "..."),
		Entry("degenerate budget -1", "abc", -1, "..."),
	)

	Describe("shortenStreamID keeps same-millisecond streams apart", func() {
		It("keeps ids differing only in the last rune apart", func() {
			a := shortenStreamID("balance:wise:01JZK3V8M2QWERTYUIOPASDFGH", eventIDWidth)
			b := shortenStreamID("balance:wise:01JZK3V8M2QWERTYUIOPASDFGX", eventIDWidth)

			Expect(a).NotTo(Equal(b))
			Expect(a).To(HaveSuffix("...TYUIOPASDFGH"))
			Expect(b).To(HaveSuffix("...TYUIOPASDFGX"))
		})

		It("produces valid UTF-8 for multi-byte ids", func() {
			shortened := shortenStreamID("balance:ümlaut:01JZK3V8M2QWERTYUIOPASDFGH", 20)

			Expect(shortened).To(Satisfy(utf8.ValidString))
		})
	})
})

var _ = Describe("stream id cells", func() {
	const (
		idA = "balance:wise:01JZK3V8M2QWERTYUIOPASDFGH"
		idB = "balance:wise:01JZK3V8M2QWERTYUIOPASDFGX"
	)

	renderCell := func(canInspect bool, streamID string) string {
		GinkgoHelper()

		return renderComponentString(
			recentEventStreamCell(
				"/dashboard",
				"test-nonce",
				canInspect,
				RecentEvent{StreamID: streamID, StreamType: "balance"},
			),
		)
	}

	It("keeps same-millisecond streams apart in the overview recent-events cell", func() {
		htmlA := renderCell(true, idA)
		htmlB := renderCell(true, idB)

		Expect(htmlA).NotTo(Equal(htmlB))
		Expect(htmlA).To(ContainSubstring("TYUIOPASDFGH"))
		Expect(htmlB).To(ContainSubstring("TYUIOPASDFGX"))
		Expect(htmlA).To(ContainSubstring(`title="` + idA + `"`))
		Expect(htmlB).To(ContainSubstring(`title="` + idB + `"`))
		Expect(htmlA).To(ContainSubstring(`data-tc-copy="` + idA + `"`))
		Expect(htmlB).To(ContainSubstring(`data-tc-copy="` + idB + `"`))
		Expect(htmlA).To(ContainSubstring(`href="/dashboard/aggregates/balance/` + idA + `"`))
		Expect(htmlB).To(ContainSubstring(`href="/dashboard/aggregates/balance/` + idB + `"`))
	})

	It("falls back to plain text without the inspect capability", func() {
		html := renderCell(false, idA)

		Expect(html).NotTo(ContainSubstring("href="))
		Expect(html).To(ContainSubstring(`title="` + idA + `"`))
		Expect(html).To(ContainSubstring(`data-tc-copy="` + idA + `"`))
	})

	It("shows the identity form with the tail in the aggregates list", func() {
		parsed, err := id.ParseStreamID(idA)
		Expect(err).NotTo(HaveOccurred())

		html := renderComponentString(
			aggregateRows("test-nonce", []listing.StreamListing{{ID: parsed, Type: id.StreamType("balance")}}),
		)

		Expect(html).To(ContainSubstring(`title="` + idA + `"`))
		Expect(html).To(ContainSubstring(`data-tc-copy="` + idA + `"`))
		Expect(html).To(ContainSubstring("balance:...QWERTYUIOPASDFGH"))
		Expect(html).NotTo(ContainSubstring("StreamMarker:"))
	})

	It("keeps the tail in page titles", func() {
		parsed, err := id.ParseStreamID(idA)
		Expect(err).NotTo(HaveOccurred())

		path := streamTitlePath(id.StreamRef{Type: id.StreamType("balance"), ID: parsed})

		Expect(path).To(Equal("balance/...TYUIOPASDFGH"))
		Expect(path).NotTo(ContainSubstring("StreamMarker"))
	})
})
