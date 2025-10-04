package reflagt

import (
	"flag"
	"fmt"
	"testing"
)

func TestFoo(t *testing.T) {
	const (
		expectedFooValue string = "loremipsum"
		expectedFooUsage string = "example foo usage"
		expectedBarValue string = "69420"
		expectedBarUsage string = "example bar usage"
	)

	f := FlagSet{
		FlagSet: flag.NewFlagSet("", flag.PanicOnError),
	}

	var flags struct {
		Foo string `flag:"foo" usage:"example foo usage"`
		Bar int    `flag:"bar" usage:"example bar usage"`
	}

	f.StructVar(&flags)
	err := f.Parse([]string{
		"-foo", expectedFooValue,
		"-bar", expectedBarValue,
	})
	if err != nil {
		t.Fatalf("error parsing flags: %v\n", err)
	}

	gotFoo := f.Lookup("foo")
	if gotFoo == nil {
		t.Error("expected flag foo to be non-nil")
	}
	if gotFoo.Usage != expectedFooUsage {
		t.Errorf("expected flag foo usage to be %q, got %q", expectedFooUsage, gotFoo.Usage)
	}
	if gotFoo.Value.String() != expectedFooValue {
		t.Errorf("expected flag foo value to be %q, got %q", expectedFooValue, gotFoo.Value)
	}
	if fmt.Sprint(flags.Foo) != expectedFooValue {
		t.Errorf("expected struct field foo to be %q, got %q", expectedFooValue, flags.Foo)
	}

	gotBar := f.Lookup("bar")
	if gotBar == nil {
		t.Error("expected flag bar to be non-nil")
	}
	if gotBar.Usage != expectedBarUsage {
		t.Errorf("expected flag bar usage to be %q, got %q", expectedBarUsage, gotBar.Usage)
	}
	if gotBar.Value.String() != expectedBarValue {
		t.Errorf("expected flag bar value to be %q, got %q", expectedBarValue, gotBar.Value)
	}
	if fmt.Sprint(flags.Bar) != expectedBarValue {
		t.Errorf("expected flag bar value to be %q, got %q", expectedBarValue, flags.Bar)
	}
}
