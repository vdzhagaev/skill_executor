package note_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"skill_executor/internal/skillkit"
	"skill_executor/internal/skills/note"
	"skill_executor/internal/storage/memory"

	"github.com/google/uuid"
)

// TestCommandArgumentOrder locks in declaration order of Arguments(), which the
// TG adapter relies on to map positional text (line 1 -> first arg, rest -> next).
func TestCommandArgumentOrder(t *testing.T) {
	skill := note.DefaultSkill(memory.NewNoteStorage())

	add, ok := skill.Command("add")
	if !ok {
		t.Fatal("command add not found")
	}

	got := make([]string, 0, len(add.Arguments()))
	for _, a := range add.Arguments() {
		got = append(got, a.Name())
	}

	want := []string{"title", "description"}
	if !slices.Equal(got, want) {
		t.Errorf("add.Arguments() order = %v, want %v", got, want)
	}
}

func fieldValue(fields []skillkit.Field, label string) (string, bool) {
	for _, f := range fields {
		if f.Label == label {
			return f.Value, true
		}
	}
	return "", false
}

func TestNoteSkill(t *testing.T) {
	ctx := context.Background()
	caller := uuid.New()
	store := memory.NewNoteStorage()
	executor := skillkit.NewExecutor()
	executor.Register(*note.DefaultSkill(store))

	titles := []string{"My New Note 1", "My New Note 2", "My New Note 3"}

	// happy path: each add returns a DetailResponse carrying the title back
	for _, title := range titles {
		res, err := executor.Execute(ctx, caller, "note", "add", map[string]string{"title": title})
		if err != nil {
			t.Fatalf("add %q: unexpected error: %v", title, err)
		}
		detail, ok := res.(skillkit.DetailResponse)
		if !ok {
			t.Fatalf("add %q: want DetailResponse, got %T", title, res)
		}
		if got, ok := fieldValue(detail.Fields, "Title"); !ok || got != title {
			t.Fatalf("add %q: Title field = %q (present=%v), want %q", title, got, ok, title)
		}
	}

	t.Run("list returns all three in order", func(t *testing.T) {
		res, err := executor.Execute(ctx, caller, "note", "list", map[string]string{})
		if err != nil {
			t.Fatalf("list: unexpected error: %v", err)
		}
		items, ok := res.(skillkit.ItemsResponse)
		if !ok {
			t.Fatalf("list: want ItemsResponse, got %T", res)
		}
		if len(items.Items) != 3 {
			t.Fatalf("list: got %d items, want 3", len(items.Items))
		}
		for j, item := range items.Items {
			want := titles[len(titles)-1-j]
			if item.Label != want {
				t.Errorf("item %d: Label = %q, want %q", j, item.Label, want)
			}
		}
	})

	// negative cases: every one must fail at Bind, before the handler runs

	t.Run("missing required title fails", func(t *testing.T) {
		_, err := executor.Execute(ctx, caller, "note", "add", map[string]string{})
		if err == nil {
			t.Fatal("add without title: want error, got nil")
		}
		if !errors.Is(err, skillkit.ErrValidation) {
			t.Errorf("missing title: want ErrValidation, got %v", err)
		}
	})

	t.Run("unknown argument fails", func(t *testing.T) {
		_, err := executor.Execute(ctx, caller, "note", "add", map[string]string{"title": "x", "foo": "bar"})
		if err == nil {
			t.Fatal("add with unknown arg: want error, got nil")
		}
		if !errors.Is(err, skillkit.ErrValidation) {
			t.Errorf("unknown arg: want ErrValidation, got %v", err)
		}
	})

	t.Run("unparseable int fails", func(t *testing.T) {
		_, err := executor.Execute(ctx, caller, "note", "list", map[string]string{"limit": "abc"})
		if err == nil {
			t.Fatal("list with limit=abc: want error, got nil")
		}
		if !errors.Is(err, skillkit.ErrValidation) {
			t.Errorf("unparseable int: want ErrValidation, got %v", err)
		}
	})

	t.Run("negative int violates constraint (ErrValidation)", func(t *testing.T) {
		_, err := executor.Execute(ctx, caller, "note", "list", map[string]string{"limit": "-5"})
		if err == nil {
			t.Fatal("list with limit=-5: want error, got nil")
		}
		if !errors.Is(err, skillkit.ErrValidation) {
			t.Errorf("list with limit=-5: want ErrValidation, got %v", err)
		}
	})

	t.Run("too-long title violates constraint (ErrValidation)", func(t *testing.T) {
		// 33 Cyrillic runes = 66 bytes; must fail on RUNE count (>32), not byte count
		long := strings.Repeat("я", 33)
		_, err := executor.Execute(ctx, caller, "note", "add", map[string]string{"title": long})
		if err == nil {
			t.Fatal("add with 33-rune title: want error, got nil")
		}
		if !errors.Is(err, skillkit.ErrValidation) {
			t.Errorf("add with long title: want ErrValidation, got %v", err)
		}
	})
}
