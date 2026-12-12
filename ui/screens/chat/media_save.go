package chat

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"gocode/internal/llm"
)

// saveMedia asks where to save media the model made and writes it there.
func (c *ChatTab) saveMedia(media llm.Media) {
	services := c.services
	go func() {
		file, err := files.Save(context.Background(), services.App, media.Name)
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err == nil {
			_, err = file.Write(media.Data)
			if closeErr := file.Close(); err == nil {
				err = closeErr
			}
		}
		if err != nil {
			services.Error("Couldn't save " + media.Name + ": " + err.Error())
			return
		}
		services.Info("Saved " + media.Name)
	}()
}
