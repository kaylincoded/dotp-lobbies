package preferences_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"app/preferences"
)

func TestFileStartsEmptyAndRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	store := preferences.NewFile(path)
	ctx := context.Background()

	got, err := store.Load(ctx)
	if err != nil || got.AutoRefresh || len(got.Watching) != 0 {
		t.Fatalf("fresh load = %+v, %v", got, err)
	}

	if err := store.Save(ctx, preferences.Preferences{AutoRefresh: true, Watching: map[string]string{"1": "Host"}}); err != nil {
		t.Fatal(err)
	}

	got, err = preferences.NewFile(path).Load(ctx)
	if err != nil || !got.AutoRefresh || got.Watching["1"] != "Host" {
		t.Fatalf("reload = %+v, %v", got, err)
	}
}

func TestFileIgnoresACorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := preferences.NewFile(path).Load(context.Background())
	if err != nil || got.AutoRefresh || got.Watching == nil {
		t.Fatalf("corrupt load = %+v, %v", got, err)
	}
}
