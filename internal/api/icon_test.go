// Copyright 2026 Jason Hall
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/runlevel-six/chrysalis/internal/service"
)

func (m *multiUser) uploadIcon(user, boardID, name string, data []byte) *httptest.ResponseRecorder {
	m.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = mw.Close()
	r := httptest.NewRequest("POST", "/api/v1/boards/"+boardID+"/icon", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set("Remote-User", user)
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	return w
}

// animatedGIF is a two-frame GIF of w×h pixels.
func animatedGIF(t *testing.T, w, h int) []byte {
	t.Helper()
	pal := color.Palette{color.White, color.Black}
	a := &gif.GIF{}
	for i := range 2 {
		f := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		f.SetColorIndex(i, i, 1)
		a.Image = append(a.Image, f)
		a.Delay = append(a.Delay, 10)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, a); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// noisyPNG is a PNG that doesn't compress, so it's well over 1 MB.
func noisyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 700, 700))
	r := rand.New(rand.NewPCG(1, 2))
	for i := range img.Pix {
		img.Pix[i] = byte(r.Uint32())
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestBoardIconImages(t *testing.T) {
	m := newMultiUser(t, testStatic)
	b := m.createBoard("alice", "Board")
	if !strings.Contains(m.as("alice", "GET", "/api/v1/boards/"+b.ID, "").Body.String(), `"iconImage":""`) {
		t.Error("a new board should have iconImage \"\"")
	}
	patch := func(body string) (*httptest.ResponseRecorder, service.Board) {
		w := m.as("alice", "PATCH", "/api/v1/boards/"+b.ID, body)
		return w, decode[service.Board](t, w)
	}
	trashed := func(id string) bool {
		t.Helper()
		row, err := m.st.GetAttachment(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		return row.DeletedAt.Valid
	}

	// A big image is scaled to 256 on its longest edge.
	w := m.uploadIcon("alice", b.ID, "leaf.png", widePNG(t, 1000, 500))
	img := decode[service.Attachment](t, w)
	if w.Code != http.StatusCreated || img.Kind != "image" || img.Width != 256 || img.Height != 128 || !img.HasThumb || img.CardID != "" {
		t.Fatalf("upload: %d %+v", w.Code, img)
	}
	patch(`{"icon":"🌱"}`)
	w, got := patch(`{"iconImage":"` + img.ID + `"}`)
	if w.Code != http.StatusOK || got.IconImage != img.ID || got.Icon != "" {
		t.Fatalf("set image: %d %+v", w.Code, got)
	}
	if got := decode[service.Board](t, m.as("alice", "GET", "/api/v1/boards/"+b.ID, "")); got.IconImage != img.ID {
		t.Fatalf("round trip: %+v", got)
	}
	// Not listed among any card's attachments; the board list carries it.
	if !strings.Contains(m.as("alice", "GET", "/api/v1/boards", "").Body.String(), img.ID) {
		t.Error("board list lacks the icon image")
	}

	// An animated GIF is kept byte for byte, even though it's over 256 px.
	anim := animatedGIF(t, 300, 300)
	w = m.uploadIcon("alice", b.ID, "wave.gif", anim)
	gifAtt := decode[service.Attachment](t, w)
	if w.Code != http.StatusCreated || gifAtt.MIME != "image/gif" {
		t.Fatalf("gif upload: %d %+v", w.Code, gifAtt)
	}
	if dl := m.as("alice", "GET", "/api/v1/attachments/"+gifAtt.ID, ""); !bytes.Equal(dl.Body.Bytes(), anim) {
		t.Errorf("animated GIF changed: %d, %d bytes", dl.Code, dl.Body.Len())
	}

	// Replacing the image trashes the old one; the new one stays.
	if w, got := patch(`{"iconImage":"` + gifAtt.ID + `"}`); w.Code != http.StatusOK || got.IconImage != gifAtt.ID {
		t.Fatalf("replace: %d %+v", w.Code, got)
	}
	if !trashed(img.ID) || trashed(gifAtt.ID) {
		t.Errorf("replace: old trashed %v, new trashed %v", trashed(img.ID), trashed(gifAtt.ID))
	}
	// A trashed image can't be chosen again.
	if w, _ := patch(`{"iconImage":"` + img.ID + `"}`); w.Code != http.StatusBadRequest {
		t.Errorf("trashed image: %d", w.Code)
	}

	// Choosing an emoji clears the image and trashes it.
	if w, got := patch(`{"icon":"🦋"}`); w.Code != http.StatusOK || got.Icon != "🦋" || got.IconImage != "" {
		t.Fatalf("emoji: %d %+v", w.Code, got)
	}
	if !trashed(gifAtt.ID) {
		t.Error("emoji didn't trash the icon image")
	}

	// Clearing with "" trashes it too, and leaves no icon.
	third := decode[service.Attachment](t, m.uploadIcon("alice", b.ID, "x.png", widePNG(t, 10, 10)))
	patch(`{"iconImage":"` + third.ID + `"}`)
	if w, got := patch(`{"iconImage":""}`); w.Code != http.StatusOK || got.IconImage != "" || got.Icon != "" {
		t.Fatalf("clear: %d %+v", w.Code, got)
	}
	if !trashed(third.ID) {
		t.Error("clearing didn't trash the icon image")
	}
	if w, _ := patch(`{"icon":"🦋","iconImage":"` + third.ID + `"}`); w.Code != http.StatusBadRequest {
		t.Errorf("both at once: %d", w.Code)
	}

	// The same image as icon and background: replacing one keeps it.
	shared := decode[service.Attachment](t, m.uploadIcon("alice", b.ID, "s.png", widePNG(t, 10, 10)))
	patch(`{"iconImage":"` + shared.ID + `","background":{"type":"image","value":"` + shared.ID + `"}}`)
	patch(`{"iconImage":""}`)
	if trashed(shared.ID) {
		t.Error("an image still used as the background was trashed")
	}

	// Refusals.
	w = m.uploadIcon("alice", b.ID, "notes.txt", []byte("not an image"))
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "A board icon has to be an image") {
		t.Errorf("non-image: %d %s", w.Code, w.Body)
	}
	if w := m.uploadIcon("alice", b.ID, "big.png", noisyPNG(t)); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "1 MB") {
		t.Errorf("over 1 MB: %d %s", w.Code, w.Body)
	}
	other := m.createBoard("alice", "Other")
	otherImg := decode[service.Attachment](t, m.uploadIcon("alice", other.ID, "x.png", widePNG(t, 10, 10)))
	if w, _ := patch(`{"iconImage":"` + otherImg.ID + `"}`); w.Code != http.StatusBadRequest {
		t.Errorf("another board's image: %d", w.Code)
	}
	if w, _ := patch(`{"iconImage":"nope"}`); w.Code != http.StatusBadRequest {
		t.Errorf("unknown image: %d", w.Code)
	}

	makeViewer(t, m, b.ID, "bob")
	if w := m.uploadIcon("bob", b.ID, "x.png", widePNG(t, 10, 10)); w.Code != http.StatusForbidden {
		t.Errorf("viewer upload: %d", w.Code)
	}
	if w := m.as("bob", "PATCH", "/api/v1/boards/"+b.ID, `{"iconImage":""}`); w.Code != http.StatusForbidden {
		t.Errorf("viewer patch: %d", w.Code)
	}
	if w := m.uploadIcon("mallory", b.ID, "x.png", widePNG(t, 10, 10)); w.Code != http.StatusNotFound {
		t.Errorf("non-member upload: %d", w.Code)
	}
	if w := m.as("mallory", "PATCH", "/api/v1/boards/"+b.ID, `{"iconImage":""}`); w.Code != http.StatusNotFound {
		t.Errorf("non-member patch: %d", w.Code)
	}
}
