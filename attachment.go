package botcomm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Attachment is an uploaded image or file embedded in a message.
type Attachment struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Mime         string `json:"mime"`
	Size         int64  `json:"size"`
	Name         string `json:"name,omitempty"`
	Width        int    `json:"width,omitempty"`
	Height       int    `json:"height,omitempty"`
	Thumb        bool   `json:"thumb,omitempty"`
	URL          string `json:"url,omitempty"`
	ThumbnailURL string `json:"thumbnailUrl,omitempty"`
}

// DownloadAttachment writes the contents of a chat attachment to dst.
func (b *Bot) DownloadAttachment(ctx context.Context, id string, dst io.Writer) error {
	if dst == nil {
		return errors.New("attachment destination is required")
	}

	return b.requestContent(ctx, http.MethodGet, "/attachments/"+url.PathEscape(id), nil, "", "", dst)
}

// UploadAttachment uploads bytes for a session. Include the returned ID in
// SendOptions.Attachments within ten minutes to attach it to a message.
func (b *Bot) UploadAttachment(ctx context.Context, sessionID, name string, data []byte) (*Attachment, error) {
	attachment := &Attachment{}
	path := fmt.Sprintf("/session/%s/attachment?name=%s", url.PathEscape(sessionID), url.QueryEscape(name))
	if err := b.requestContent(ctx, http.MethodPost, path, data, "application/octet-stream", "", attachment); err != nil {
		return nil, fmt.Errorf("failed to upload attachment: %w", err)
	}

	return attachment, nil
}
