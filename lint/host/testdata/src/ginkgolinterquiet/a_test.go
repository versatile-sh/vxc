package ginkgolinterquiet

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("things", func() {
	It("len", func() {
		s := []int{1}
		Expect(len(s)).To(Equal(1))
	})
})
