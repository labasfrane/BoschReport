package email

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/emersion/go-imap"
	_ "github.com/emersion/go-message/charset"
	"github.com/emersion/go-message/mail"
)

func ExtractCSV(msg *imap.Message, section *imap.BodySectionName, outputPath string) error {
	r := msg.GetBody(section)

	mr, err := mail.CreateReader(r)
	if err != nil {
		return err
	}

	for {
		p, err := mr.NextPart()

		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		switch h := p.Header.(type) {
		case *mail.AttachmentHeader:
			filename, _ := h.Filename()
			fmt.Println("Found attachment:", filename)
			isCSV := strings.HasSuffix(filename, ".csv")
			if isCSV {
				data, err := io.ReadAll(p.Body)
				if err != nil {
					return err
				}

				os.MkdirAll(filepath.Dir(outputPath), 0755)
				os.WriteFile(outputPath, data, 0644)
				return nil
			}

		case *mail.InlineHeader:
			continue
		}
	}

	return fmt.Errorf("no CSV attachment found")
}
