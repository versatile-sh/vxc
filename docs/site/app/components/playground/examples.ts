export type Example = { id: string; mode: 'format' | 'lint'; code: string; rules?: string[] };

export const examples: Example[] = [
  {
    id: 'format',
    mode: 'format',
    code: `package orders

import (
	"strings"
	"fmt"
	"context"
)

type Order struct{
	ID    string
	Items []string
}

func (o *Order) Describe(ctx context.Context) string {
	var parts []string
	for i := 0; i < len(o.Items[0:]); i++ {
		parts = append(parts, strings.ToUpper(o.Items[i]))
	}
	return fmt.Sprintf("%s: %s", o.ID,   strings.Join(parts, ", "))
}
`,
  },
  {
    id: 'fumpt',
    mode: 'format',
    code: `package orders

import "errors"

var ErrEmpty = errors.New("empty")

func Check(items []string) error {

	if len(items) == 0 {

		return ErrEmpty
	}
	var total int = 0
	for range items { total++ }

	return nil
}
`,
  },
  {
    id: 'lint',
    mode: 'lint',
    rules: ['doc-comment', 'no-init', 'forbid-call', 'named-result'],
    code: `package orders

import "fmt"

func init() {
	fmt.Println("orders ready")
}

func Total(prices []int) (sum int) {
	for _, p := range prices {
		sum += p // running total
	}
	return sum
}

func Report(prices []int) {
	fmt.Println(Total(prices))
}
`,
  },
  {
    id: 'hot',
    mode: 'lint',
    rules: ['doc-comment', 'clock-seam', 'regexp-on-hot-path'],
    code: `package match

import (
	"regexp"
	"time"
)

// Stamp returns the current time.
func Stamp() time.Time {
	return time.Now()
}

// Count counts the words that look like an order id.
func Count(words []string) int {
	n := 0
	for _, w := range words {
		if regexp.MustCompile("^ord-[0-9]+$").MatchString(w) {
			n++
		}
	}
	return n
}
`,
  },
];
