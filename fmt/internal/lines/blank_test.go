package lines_test

import (
	"testing"

	"github.com/versatile-sh/vxc/fmt/internal/lines"
)

func TestCompositeKeepsBlankLineBeforeSplitElement(t *testing.T) {
	src := "package p\n\nvar x = map[string]string{\n\t\"a\": \"b\",\n\n\t\"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee\": modelllllllllllllllllllllllllll(server.Location.Name), // kept\n\t\"f\": \"g\",\n}\n"
	want := "package p\n\nvar x = map[string]string{\n\t\"a\": \"b\",\n\n\t\"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee\": modelllllllllllllllllllllllllll(\n\t\tserver.Location.Name,\n\t), // kept\n\t\"f\": \"g\",\n}\n"
	got, err := lines.Process([]byte(src), lines.Default())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
