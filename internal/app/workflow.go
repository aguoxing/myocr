package app

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"myocr/internal/export"
	"myocr/internal/i18n"
	"myocr/internal/imageio"
	"myocr/internal/layout"
	"myocr/internal/ocr"
)

// picture is an image ready to show and to recognize.
type picture struct {
	name string
	path string
	img  *imageio.Image
	src  ui.ImageSource
}

// batchItem is one image of the batch and what recognizing it gave.
type batchItem struct {
	name   string
	path   string
	img    *imageio.Image
	src    ui.ImageSource
	result *ocr.Result
	text   string
	err    string

	// What the batch's views show, as the item changes.
	textSig *ui.Signal[string]
	errSig  *ui.Signal[string]
}

func newBatchItem(p *picture) *batchItem {
	return &batchItem{
		name: p.name, path: p.path, img: p.img, src: p.src,
		textSig: ui.NewSignal(""), errSig: ui.NewSignal(""),
	}
}

func imageFilters() []mygo.FileFilter {
	return []mygo.FileFilter{
		{Name: i18n.T("Images"), Extensions: []string{"png", "jpg", "jpeg", "bmp", "gif", "webp"}},
		{Name: i18n.T("All files"), Extensions: []string{"*"}},
	}
}

func decodePicture(name, path string, data []byte) (*picture, error) {
	img, err := imageio.Normalize(data)
	if err != nil {
		return nil, err
	}
	src, err := ui.DecodeImage(img.Data)
	if err != nil {
		return nil, err
	}
	return &picture{name: name, path: path, img: img, src: src}, nil
}

// dropPaths takes files dropped on the window: into the batch on its page,
// otherwise as the image to recognize.
func (a *app) dropPaths(paths []string) {
	if len(paths) == 0 {
		return
	}
	if a.page.Peek() == pageBatch {
		a.loadPaths(paths, true)
		return
	}
	a.loadPaths(paths, false)
}

// loadPaths reads images off the UI thread: all of them into the batch, or
// the first as the image to recognize.
func (a *app) loadPaths(paths []string, toBatch bool) {
	if len(paths) == 0 {
		return
	}
	if !toBatch {
		paths = paths[:1]
	}
	for _, path := range paths {
		path := path
		go func() {
			data, err := os.ReadFile(path)
			var p *picture
			if err == nil {
				p, err = decodePicture(filepath.Base(path), path, data)
			}
			a.post(func() {
				if err != nil {
					a.showToast(i18n.Tf("Could not open %s", filepath.Base(path)))
					return
				}
				if toBatch {
					a.appendBatch(p)
				} else {
					a.loadPicture(p)
				}
			})
		}()
	}
}

// openImageAsync opens a file the system asked the app to open.
func (a *app) openImageAsync(path string) {
	a.loadPaths([]string{path}, false)
}

// openImageDialog asks for one image to recognize.
func (a *app) openImageDialog() {
	title := i18n.T("Open Image")
	filters := imageFilters()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   title,
			Filters: filters,
		})
		if err != nil {
			a.post(func() { a.showToast(err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		a.loadPaths(paths, false)
	}()
}

// addImagesDialog asks for images to add to the batch.
func (a *app) addImagesDialog() {
	title := i18n.T("Add Images")
	filters := imageFilters()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    title,
			Filters:  filters,
			Multiple: true,
		})
		if err != nil {
			a.post(func() { a.showToast(err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		a.loadPaths(paths, true)
	}()
}

// pasteImage takes an image, or an image file, from the clipboard.
func (a *app) pasteImage() {
	go func() {
		if data, err := mygo.Clipboard.ReadFormat(transfer.PNG); err == nil && len(data) > 0 {
			a.post(func() { a.adoptImage("Clipboard.png", data) })
			return
		}
		if files, err := mygo.Clipboard.ReadFiles(); err == nil && len(files) > 0 {
			a.loadPaths(files[:1], false)
			return
		}
		a.post(func() { a.showToast(i18n.T("No image on the clipboard")) })
	}()
}

func (a *app) adoptImage(name string, data []byte) {
	p, err := decodePicture(name, "", data)
	if err != nil {
		a.showToast(i18n.T("The clipboard has no readable image"))
		return
	}
	a.loadPicture(p)
}

// loadPicture shows p and recognizes it, discarding any result on its way.
func (a *app) loadPicture(p *picture) {
	a.img.Set(p)
	a.imgSrc = p.src
	a.zoom.Set(0)
	a.panX, a.panY, a.fitScale = 0, 0, 0
	a.result.Set(nil)
	a.resultText.Set("")
	a.selected.Set(-1)
	a.errText.Set("")
	a.busy.Set(false)
	a.jobGen++
	a.showPage(pageRecognize)
	a.recognize()
}

// recognizePreview recognizes the image the menu asked for.
func (a *app) recognizePreview() {
	a.showPage(pageRecognize)
	a.recognize()
}

// recognize runs OCR on the image off the UI thread; a newer run, or another
// image, makes its answer stale.
func (a *app) recognize() {
	img := a.img.Peek()
	if img == nil {
		a.showToast(i18n.T("Open an image first"))
		return
	}
	if a.busy.Peek() {
		return
	}
	a.jobGen++
	gen := a.jobGen
	a.busy.Set(true)
	a.errText.Set("")
	data := img.img.Data
	go func() {
		r, err := a.eng.Recognize(data)
		a.post(func() {
			if gen != a.jobGen {
				return
			}
			a.busy.Set(false)
			if err != nil {
				a.errText.Set(err.Error())
				a.showToast(i18n.T("Recognition failed"))
				return
			}
			a.result.Set(r)
			text := layout.Text(r, a.layoutMode())
			a.resultText.Set(text)
			a.selected.Set(-1)
			// The boxes are painted over the preview, which nothing else
			// repaints when a result arrives.
			a.repaintPreview()
			if a.settings.AutoCopy && text != "" {
				a.copyText(text)
			}
		})
	}()
}

func (a *app) copyText(text string) {
	if text == "" {
		a.showToast(i18n.T("Nothing to copy"))
		return
	}
	if err := mygo.Clipboard.Write(transfer.TextData(text)); err != nil {
		a.showToast(err.Error())
		return
	}
	a.showToast(i18n.T("Copied to the clipboard"))
}

func (a *app) copyResultText() {
	a.copyText(a.resultText.Peek())
}

// exportResult saves the recognized text as "txt", "md" or "json".
func (a *app) exportResult(kind string) {
	r := a.result.Peek()
	if r == nil {
		a.showToast(i18n.T("No result to export"))
		return
	}
	base := "ocr"
	if img := a.img.Peek(); img != nil && img.name != "" {
		base = strings.TrimSuffix(img.name, filepath.Ext(img.name))
	}
	text := a.resultText.Peek()
	content, ext := "", ".txt"
	switch kind {
	case "md":
		content, ext = export.Markdown(base, text), ".md"
	case "json":
		data, err := export.JSON(r)
		if err != nil {
			a.showToast(err.Error())
			return
		}
		content, ext = string(data), ".json"
	default:
		content = text
	}
	a.saveText(base+ext, content)
}

func (a *app) saveText(name, content string) {
	title := i18n.T("Export")
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: title, DefaultPath: name})
		if err != nil {
			a.post(func() { a.showToast(err.Error()) })
			return
		}
		if path == "" {
			return
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			a.post(func() { a.showToast(err.Error()) })
			return
		}
		base := filepath.Base(path)
		a.post(func() { a.showToast(i18n.Tf("Saved %s", base)) })
	}()
}
