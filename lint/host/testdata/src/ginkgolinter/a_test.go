package ginkgolinter

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("things", func() {
	It("len", func() {
		s := []int{1}
		Expect(len(s)).To(Equal(1)) // want "wrong length assertion"
	})
	It("nil", func() {
		var p *int
		Expect(p).To(Equal(nil)) // want "wrong nil assertion"
	})
})
