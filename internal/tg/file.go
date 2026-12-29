package tg

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"path/filepath"

	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/message/styling"
	"github.com/gotd/td/telegram/message/unpack"
	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
	"github.com/pkg/errors"
)

// nolint:lll
type SendFileArguments struct {
	Name    string `json:"name" jsonschema:"required,description=Name of the dialog"`
	Path    string `json:"path" jsonschema:"required,description=Absolute path of the local file"`
	Caption string `json:"caption,omitempty" jsonschema:"description=Plain text shown under the file"`
	DryRun  bool   `json:"dry_run,omitempty" jsonschema:"description=Check the dialog and the file without uploading or sending"`
}

type SendFileResponse struct {
	Sent      bool   `json:"sent"`
	MessageID int    `json:"message_id,omitempty"`
	File      string `json:"file"`
	Size      int64  `json:"size"`
}

// SendFile uploads a local file and sends it to the dialog right away, not as a draft.
func (c *Client) SendFile(args SendFileArguments) (*mcp.ToolResponse, error) {
	var rsp SendFileResponse
	client := c.T()
	if err := client.Run(context.Background(), func(ctx context.Context) (err error) {
		rsp, err = sendFile(ctx, client.API(), args)
		return err
	}); err != nil {
		return nil, errors.Wrap(err, "failed to send file")
	}

	jsonData, err := json.Marshal(rsp)
	if err != nil {
		return nil, errors.Wrap(err, "failed to marshal response")
	}

	return mcp.NewToolResponse(mcp.NewTextContent(string(jsonData))), nil
}

func sendFile(ctx context.Context, api *tg.Client, args SendFileArguments) (SendFileResponse, error) {
	if !filepath.IsAbs(args.Path) {
		return SendFileResponse{}, fmt.Errorf("path must be absolute: %q", args.Path)
	}

	info, err := os.Stat(args.Path)
	if err != nil {
		return SendFileResponse{}, fmt.Errorf("read file: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return SendFileResponse{}, fmt.Errorf("not a regular file or empty: %q", args.Path)
	}

	inputPeer, err := getInputPeerFromName(ctx, api, args.Name)
	if err != nil {
		return SendFileResponse{}, fmt.Errorf("get inputPeer from name: %w", err)
	}

	rsp := SendFileResponse{File: info.Name(), Size: info.Size()}
	if args.DryRun {
		return rsp, nil
	}

	var caption []message.StyledTextOption
	if args.Caption != "" {
		caption = append(caption, styling.Plain(args.Caption))
	}

	chat := message.NewSender(api).To(inputPeer)
	uploaded, err := chat.Upload(message.FromPath(args.Path)).AsInputFile(ctx)
	if err != nil {
		return SendFileResponse{}, fmt.Errorf("upload: %w", err)
	}

	mimeType := mime.TypeByExtension(filepath.Ext(info.Name()))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// Telegram apps show the name from the filename attribute, not from the upload.
	document := message.File(uploaded, caption...).Filename(info.Name()).MIME(mimeType)
	rsp.MessageID, err = unpack.MessageID(chat.Media(ctx, document))
	if err != nil {
		return SendFileResponse{}, fmt.Errorf("send: %w", err)
	}
	rsp.Sent = true

	return rsp, nil
}
