package app

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/go-telegram/bot/models"
)

type attachment struct {
	file        models.InputFile
	data        []byte
	filename    string
	contentType string
	size        int
	upload      bool
}

type outgoing struct {
	richFormat string
	text       string
	parseMode  string
	attachment *attachment
	asDocument bool
	fallback   bool
	buttons    []string
	silent     bool
	retries    int
}

func (opts cliOptions) outgoing(stdin io.Reader) (outgoing, error) {
	message := outgoing{text: opts.text.value, parseMode: opts.parseMode.value, buttons: opts.buttons, silent: opts.silent, retries: opts.retry.value}
	if opts.rich.set || opts.richHTML.set {
		path := opts.rich.value
		message.richFormat = "markdown"
		if opts.richHTML.set {
			path = opts.richHTML.value
			message.richFormat = "html"
		}
		if path != "-" {
			file, err := os.Open(path)
			if err != nil {
				return outgoing{}, err
			}
			defer file.Close()
			stdin = file
		}
		// Bound raw markup separately from Telegram's parsed text limit.
		const maxSource = 1 << 20
		data, err := io.ReadAll(io.LimitReader(stdin, maxSource+1))
		if err != nil {
			return outgoing{}, err
		}
		if len(data) > maxSource || !utf8.Valid(data) || len(bytes.TrimSpace(data)) == 0 {
			return outgoing{}, errors.New("rich input must be non-empty UTF-8 up to 1 MiB")
		}
		message.text = string(data)
		message.parseMode = ""
		return message, nil
	}
	source := opts.image
	if opts.file.set {
		source = opts.file
		message.asDocument = true
	}
	if !source.set {
		return message, nil
	}
	if message.parseMode == "" && utf8.RuneCountInString(message.text) > maxCaptionLength {
		return outgoing{}, fmt.Errorf("--text caption must be at most %d characters", maxCaptionLength)
	}
	attachment, err := resolveAttachmentFrom(source.value, opts.filename.value, stdin)
	if err != nil {
		return outgoing{}, err
	}
	if !message.asDocument && attachment.upload && (attachment.size > maxPhotoSize || !strings.HasPrefix(attachment.contentType, "image/")) {
		message.asDocument = true
		message.fallback = true
	}
	message.attachment = &attachment
	return message, nil
}

func resolveAttachmentFrom(source, filename string, stdin io.Reader) (attachment, error) {
	source = strings.TrimSpace(source)
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		if filename == "" {
			filename = filepath.Base(strings.Split(strings.TrimRight(source, "/"), "?")[0])
		}
		return attachment{file: &models.InputFileString{Data: source}, filename: filename}, nil
	}

	var data []byte
	var inferredName string
	switch {
	case strings.HasPrefix(source, "data:"):
		comma := strings.IndexByte(source, ',')
		if comma < 0 || !strings.Contains(source[:comma], ";base64") {
			return attachment{}, errors.New("attachment data URI must be base64 encoded")
		}
		decoded, err := decodeBase64(source[comma+1:])
		if err != nil {
			return attachment{}, fmt.Errorf("decode attachment data URI: %w", err)
		}
		data = decoded
	case source == "-":
		raw, err := io.ReadAll(stdin)
		if err != nil {
			return attachment{}, fmt.Errorf("read attachment stdin: %w", err)
		}
		if decoded, err := decodeBase64(string(raw)); err == nil {
			data = decoded
		} else {
			data = raw
		}
	default:
		path := expandHome(source)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			data, err = os.ReadFile(path)
			if err != nil {
				return attachment{}, fmt.Errorf("read attachment: %w", err)
			}
			inferredName = filepath.Base(path)
		} else if decoded, err := decodeBase64(source); err == nil && len(strings.TrimSpace(source)) >= 64 {
			data = decoded
		} else {
			return attachment{}, errors.New("attachment must be a URL, a file path, a data URI, or base64 data")
		}
	}
	contentType := http.DetectContentType(data)
	if filename == "" {
		filename = inferredName
	}
	if filename == "" {
		filename = filenameForContentType(contentType)
	}
	return attachment{
		file:        &models.InputFileUpload{Filename: filename, Data: bytes.NewReader(data)},
		data:        data,
		filename:    filename,
		contentType: contentType,
		size:        len(data),
		upload:      true,
	}, nil
}

func (a attachment) inputFile() models.InputFile {
	if !a.upload {
		return a.file
	}
	return &models.InputFileUpload{Filename: a.filename, Data: bytes.NewReader(a.data)}
}

func decodeBase64(value string) ([]byte, error) {
	value = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, value)
	if decoded, err := base64.StdEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	return base64.RawStdEncoding.DecodeString(value)
}

func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(path, "~/"))
		}
	}
	return path
}

func filenameForContentType(contentType string) string {
	switch contentType {
	case "image/png":
		return "image.png"
	case "image/jpeg":
		return "image.jpg"
	case "image/gif":
		return "image.gif"
	case "application/pdf":
		return "file.pdf"
	default:
		return "file.bin"
	}
}
