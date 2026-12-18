package scheduler

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"narasla_bot/sqlite"
	"narasla_bot/storage"
)

type testStorage struct {
	*sqlite.Storage
}

func (s testStorage) ListEnabledUsers(context.Context) ([]storage.User, error) {
	return []storage.User{
		{OwnerID: 1, ChatID: 1, Timezone: "Asia/Almaty"},
		{OwnerID: 2, ChatID: 2, Timezone: "Asia/Almaty"},
	}, nil
}

type testSender func(context.Context, int64, string) error

func (send testSender) SendMessage(ctx context.Context, chatID int64, text string) error {
	return send(ctx, chatID, text)
}

func TestStepContinuesAndRecordsPrivateFallback(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.New(filepath.Join(t.TempDir(), "storage.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Init(ctx); err != nil {
		t.Fatal(err)
	}

	const savedURL = "https://example.com/video"
	for _, page := range []storage.Page{
		{OwnerID: 1, ChatID: 1, URL: savedURL},
		{OwnerID: 2, ChatID: -100, URL: savedURL},
	} {
		if err := db.UpdateUserInfo(ctx, page.OwnerID, page.OwnerID, "tester"); err != nil {
			t.Fatal(err)
		}
		if err := db.UpdateLastSendAt(ctx, page.OwnerID, 0, 0, 0); err != nil {
			t.Fatal(err)
		}
		if err := db.Save(ctx, &page); err != nil {
			t.Fatal(err)
		}
	}

	sender := testSender(func(_ context.Context, chatID int64, text string) error {
		switch chatID {
		case 1:
			return errors.New("bot was blocked by the user")
		case -100:
			return errors.New("bot was kicked")
		case 2:
			if text != "The Group is no longer accessible. Here is your page:\n"+savedURL {
				t.Errorf("unexpected private reminder %q", text)
			}
			return nil
		default:
			t.Fatalf("unexpected chat %d", chatID)
			return nil
		}
	})
	if err := New(testStorage{db}, sender, 0).step(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PickRandom(ctx, 1); err != nil {
		t.Fatalf("failed reminder should leave the page saved: %v", err)
	}
	if _, err := db.PickRandom(ctx, 2); !errors.Is(err, storage.ErrNoSavedPages) {
		t.Fatalf("delivered reminder should remove the page, got %v", err)
	}
	user, err := db.GetUserInfo(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !user.LastSendAt.Valid || user.LastSendAt.Int64 == 0 {
		t.Fatal("successful fallback should record delivery")
	}
}
