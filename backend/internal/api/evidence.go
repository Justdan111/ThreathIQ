package api

import (
	"errors"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	"github.com/Justdan111/ThreathIQ/backend/internal/store"
)

var errPhoto = errors.New("unreadable photo")

func (a *API) photoPath(id string) string { return filepath.Join(a.cfg.UploadDir, id+".jpg") }

// savePhoto decodes and re-encodes the image. Only pixels survive, which drops
// embedded GPS and device details along with anything hidden in the file.
func (a *API) savePhoto(fh *multipart.FileHeader) (store.Photo, error) {
	a.decode <- struct{}{}
	defer func() { <-a.decode }()

	src, err := fh.Open()
	if err != nil {
		return store.Photo{}, err
	}
	defer src.Close()
	// Check the declared size first: a tiny file can expand to gigabytes.
	head, _, err := image.DecodeConfig(src)
	if err != nil || head.Width < 1 || head.Height < 1 || head.Width > maxPixels/head.Height {
		return store.Photo{}, errPhoto
	}
	if _, err := src.Seek(0, 0); err != nil {
		return store.Photo{}, err
	}
	img, _, err := image.Decode(src)
	if err != nil {
		return store.Photo{}, errPhoto
	}
	if err := os.MkdirAll(a.cfg.UploadDir, 0o750); err != nil {
		return store.Photo{}, err
	}
	p := store.Photo{ID: store.NewID("evd"), Width: head.Width, Height: head.Height}
	dst, err := os.OpenFile(a.photoPath(p.ID), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return p, err
	}
	if err = errors.Join(jpeg.Encode(dst, img, &jpeg.Options{Quality: 85}), dst.Close()); err != nil {
		os.Remove(a.photoPath(p.ID))
	}
	return p, err
}

func (a *API) getEvidence(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	// The id must exist in the database before it is used in a path.
	if err := a.store.PhotoVisible(r.Context(), viewer(r), id); err != nil {
		failErr(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=300")
	http.ServeFile(w, r, a.photoPath(id))
}
