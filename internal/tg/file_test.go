package tg

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

// fakeTelegram records what would go to Telegram and answers like the server.
type fakeTelegram struct {
	uploaded []byte
	sent     *tg.MessagesSendMediaRequest
}

func (f *fakeTelegram) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	switch req := in.(type) {
	case *tg.UploadSaveFilePartRequest:
		f.uploaded = append(f.uploaded, req.Bytes...)
		out.(*tg.BoolBox).Bool = &tg.BoolTrue{}
	case *tg.MessagesSendMediaRequest:
		f.sent = req
		out.(*tg.UpdatesBox).Updates = &tg.UpdateShortSentMessage{ID: 42}
	default:
		return fmt.Errorf("unexpected request %T", in)
	}
	return nil
}

func TestSendFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kit.zip")
	if err := os.WriteFile(path, []byte("zip content"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := SendFileArguments{Name: getUsername(&tg.User{ID: 7, AccessHash: -99}), Path: path, Caption: "hello"}

	t.Run("dry run sends nothing", func(t *testing.T) {
		fake := &fakeTelegram{}
		dry := args
		dry.DryRun = true
		rsp, err := sendFile(context.Background(), tg.NewClient(fake), dry)
		if err != nil {
			t.Fatal(err)
		}
		if rsp.Sent || fake.sent != nil || fake.uploaded != nil {
			t.Fatalf("dry run reached Telegram: %+v", rsp)
		}
	})

	t.Run("sends file to a user without username", func(t *testing.T) {
		fake := &fakeTelegram{}
		rsp, err := sendFile(context.Background(), tg.NewClient(fake), args)
		if err != nil {
			t.Fatal(err)
		}
		if !rsp.Sent || rsp.MessageID != 42 || string(fake.uploaded) != "zip content" {
			t.Fatalf("unexpected result: %+v, uploaded %q", rsp, fake.uploaded)
		}
		peer, ok := fake.sent.Peer.(*tg.InputPeerUser)
		if !ok || peer.UserID != 7 || peer.AccessHash != -99 {
			t.Fatalf("wrong peer: %v", fake.sent.Peer)
		}
		if fake.sent.Message != "hello" {
			t.Fatalf("wrong caption: %q", fake.sent.Message)
		}
		media := fake.sent.Media.(*tg.InputMediaUploadedDocument)
		var shown string
		for _, a := range media.Attributes {
			if f, ok := a.(*tg.DocumentAttributeFilename); ok {
				shown = f.FileName
			}
		}
		if shown != "kit.zip" || media.MimeType != "application/zip" {
			t.Fatalf("shown as %q (%s)", shown, media.MimeType)
		}
	})

	t.Run("rejects relative path", func(t *testing.T) {
		bad := args
		bad.Path = "kit.zip"
		if _, err := sendFile(context.Background(), tg.NewClient(&fakeTelegram{}), bad); err == nil {
			t.Fatal("expected an error")
		}
	})
}
