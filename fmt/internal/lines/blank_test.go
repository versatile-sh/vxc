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

func TestLastArgumentBreakAndIdempotentBreaks(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"a call argument that is itself a call keeps the closing parenthesis on its own line", "package p\n\nfunc f() {\n\tif action == \"init\" {\n\t\tcmd.Flags().StringSliceVar(&kinds, \"component-configs\", kinds,\n\t\t\tfmt.Sprintf(\"A comma-separated list for component config API objects to print the default values for. Available values: %v. If this flag is not set, no component configs will be printed.\", getSupportedComponentConfigKinds()))\n\t}\n}\n", "package p\n\nfunc f() {\n\tif action == \"init\" {\n\t\tcmd.Flags().StringSliceVar(&kinds, \"component-configs\", kinds,\n\t\t\tfmt.Sprintf(\"A comma-separated list for component config API objects to print the default values for. Available values: %v. If this flag is not set, no component configs will be printed.\", getSupportedComponentConfigKinds()),\n\t\t)\n\t}\n}\n"},
		{"an argument chain split at the dots adds no blank line before the next argument", "package p\n\nfunc f() {\n\tif x {\n\t\twarnings = append(warnings, fmt.Sprintf(\n\t\t\t\"%s: fractional byte value %q is invalid, must be an integer\",\n\t\t\tfieldPath.Child(\"resources\").Child(\"requests\").Key(core.ResourceStorage.String()), requestValue.String()))\n\t}\n}\n", "package p\n\nfunc f() {\n\tif x {\n\t\twarnings = append(warnings, fmt.Sprintf(\n\t\t\t\"%s: fractional byte value %q is invalid, must be an integer\",\n\t\t\tfieldPath.Child(\"resources\").\n\t\t\t\tChild(\"requests\").\n\t\t\t\tKey(core.ResourceStorage.String()),\n\t\t\trequestValue.String(),\n\t\t))\n\t}\n}\n"},
	} {
		got, err := lines.Process([]byte(c.src), lines.Default())
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("%s:\ngot:\n%s\nwant:\n%s", c.name, got, c.want)
		}
	}
}
