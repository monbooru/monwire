package workertest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/monbooru/monwire/worker"
)

func fakeServer(t *testing.T) (*Fake, *worker.Client) {
	t.Helper()
	f := &Fake{
		Token:  "tok",
		Info:   worker.Info{Name: "gpu-box", Provider: "cuda", Slots: 4, Tasks: []string{worker.TaskTag}},
		Models: []worker.Model{{Name: "wd", Kind: worker.KindTagger, Digest: "d1", Input: worker.Input{Size: 2, Fill: [3]uint8{255, 255, 255}}, Labels: 2, LabelsETag: `"e1"`, Ready: true}},
		Labels: map[string]worker.Labels{"wd": {Model: "wd", ETag: `"e1"`, CategoryScheme: "wd14_numeric", Labels: []worker.Label{{Name: "1girl"}, {Name: "miku", CategoryID: 4}}}},
	}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, &worker.Client{BaseURL: srv.URL, Token: "tok"}
}

func TestClientReadsTheFake(t *testing.T) {
	f, c := fakeServer(t)
	ctx := context.Background()
	info, err := c.Info(ctx)
	if err != nil || info.Name != "gpu-box" || info.Slots != 4 {
		t.Fatalf("info = %+v, %v", info, err)
	}
	models, err := c.Models(ctx)
	if err != nil || len(models) != 1 || models[0].Input.Size != 2 {
		t.Fatalf("models = %+v, %v", models, err)
	}
	labels, changed, err := c.Labels(ctx, "wd", "")
	if err != nil || !changed || len(labels.Labels) != 2 || labels.Labels[1].CategoryID != 4 {
		t.Fatalf("labels = %+v, %v, %v", labels, changed, err)
	}
	if _, changed, err := c.Labels(ctx, "wd", `"e1"`); err != nil || changed {
		t.Errorf("labels with a current etag: changed %v, %v", changed, err)
	}
	resp, err := c.Tag(ctx, worker.TagRequest{Models: []string{"wd"}, Priority: worker.PriorityInteractive, Frames: worker.FrameSpec{Size: 2}}, [][]byte{make([]byte, 12), make([]byte, 12)})
	if err != nil || len(resp.Results[0].Frames) != 2 {
		t.Fatalf("tag = %+v, %v", resp, err)
	}
	if call := f.Calls[0]; call.Frames != (worker.FrameSpec{Format: worker.FormatRGB8, Size: 2, Count: 2}) || call.Priority != worker.PriorityInteractive {
		t.Errorf("the worker got %+v", call)
	}
}

func TestTheFakeRefusesATagCallAsTheWorkerDoes(t *testing.T) {
	f, c := fakeServer(t)
	f.Models = append(f.Models, worker.Model{Name: "up", Kind: worker.KindUpscaler, Scale: 4, Input: worker.Input{Size: 2}, Ready: true})
	for _, tc := range []struct {
		models []string
		size   int
		status int
		code   string
	}{
		{[]string{"up"}, 2, http.StatusBadRequest, worker.CodeBadRequest},
		{[]string{"wd"}, 1, http.StatusBadRequest, worker.CodeBadRequest},
		{[]string{"wd", "nope"}, 2, http.StatusConflict, worker.CodeNotReady},
	} {
		frames := [][]byte{make([]byte, tc.size*tc.size*3)}
		_, err := c.Tag(context.Background(), worker.TagRequest{Models: tc.models, Frames: worker.FrameSpec{Size: tc.size}}, frames)
		var se *worker.StatusError
		if !errors.As(err, &se) || se.Status != tc.status || se.Code != tc.code {
			t.Errorf("tag %v at %d px: %v, want %d %s", tc.models, tc.size, err, tc.status, tc.code)
		}
	}
}

func TestClientTellsARefusalFromATransportFailure(t *testing.T) {
	_, c := fakeServer(t)
	ctx := context.Background()
	_, err := c.Tag(ctx, worker.TagRequest{Models: []string{"nope"}, Frames: worker.FrameSpec{Size: 2}}, [][]byte{make([]byte, 12)})
	var se *worker.StatusError
	if !errors.As(err, &se) || se.Status != http.StatusConflict || se.Code != worker.CodeNotReady || worker.IsTransport(err) {
		t.Errorf("unknown model: %v", err)
	}
	c.Token = "wrong"
	if _, err := c.Info(ctx); !errors.As(err, &se) || se.Status != http.StatusUnauthorized {
		t.Errorf("bad token: %v", err)
	}

	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	c = &worker.Client{BaseURL: gone.URL}
	if _, err := c.Info(ctx); !worker.IsTransport(err) {
		t.Errorf("closed server: %v, want a transport failure", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.Info(cancelled); worker.IsTransport(err) {
		t.Errorf("cancelled call counted as a transport failure: %v", err)
	}
}

func TestClientSendsAndRemovesAModelThroughTheFake(t *testing.T) {
	f, c := fakeServer(t)
	ctx := context.Background()
	body := "weights"
	sum := sha256.Sum256([]byte(body))
	setFree := func(n int64) {
		f.Mu.Lock()
		f.Info.FreeBytes = &n
		f.Mu.Unlock()
	}
	setFree(worker.FreeMargin + 100)
	f.Mu.Lock()
	f.Info.ModelsWritable = true
	f.Catalog = []worker.CatalogEntry{{Name: "wd", Files: []worker.CatalogFile{
		{Filename: "model.onnx", Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:])},
		{Filename: "tags.csv"},
	}}}
	f.Mu.Unlock()
	info, err := c.Info(ctx)
	if err != nil || info.FreeBytes == nil || *info.FreeBytes != worker.FreeMargin+100 || !info.ModelsWritable {
		t.Fatalf("info = %+v, %v", info, err)
	}
	put := func(model, file string, size int64, data string) error {
		return c.PutModelFile(ctx, model, file, size, strings.NewReader(data))
	}
	for _, tc := range []struct {
		name        string
		model, file string
		size        int64
		data        string
		status      int
		code        string
	}{
		{"a model out of the catalog", "nope", "model.onnx", 7, body, http.StatusNotFound, worker.CodeUnknownModel},
		{"a file out of the entry", "wd", "other.onnx", 7, body, http.StatusNotFound, worker.CodeUnknownFile},
		{"a file the catalog has no hash for", "wd", "tags.csv", 7, body, http.StatusNotFound, worker.CodeUnknownFile},
		{"a wrong length", "wd", "model.onnx", 6, body[:6], http.StatusBadRequest, worker.CodeBadRequest},
		{"a wrong hash", "wd", "model.onnx", 7, "WEIGHTS", http.StatusUnprocessableEntity, worker.CodeBadHash},
	} {
		var se *worker.StatusError
		if err := put(tc.model, tc.file, tc.size, tc.data); !errors.As(err, &se) || se.Status != tc.status || se.Code != tc.code || worker.IsTransport(err) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	f.Mu.Lock()
	f.InUse = []string{"wd"}
	f.Mu.Unlock()
	var se *worker.StatusError
	if err := put("wd", "model.onnx", 7, body); !errors.As(err, &se) || se.Status != http.StatusConflict {
		t.Errorf("a model in use: %v", err)
	}
	if err := c.DeleteModel(ctx, "wd"); !errors.As(err, &se) || se.Status != http.StatusConflict {
		t.Errorf("removing a model in use: %v", err)
	}
	f.Mu.Lock()
	f.InUse = nil
	f.Mu.Unlock()
	setFree(worker.FreeMargin)
	if err := put("wd", "model.onnx", 7, body); !errors.As(err, &se) || se.Status != http.StatusInsufficientStorage || se.Code != worker.CodeNoSpace {
		t.Errorf("too little space: %v", err)
	}
	setFree(worker.FreeMargin + 100)
	if err := put("wd", "model.onnx", 7, body); err != nil || !slices.Equal(f.Puts, []string{"wd/model.onnx"}) {
		t.Fatalf("put: %v, kept %v", err, f.Puts)
	}
	if err := c.DeleteModel(ctx, "wd"); err != nil || !slices.Equal(f.Deletes, []string{"wd"}) || len(f.Models) != 0 {
		t.Fatalf("delete: %v, removed %v, left %v", err, f.Deletes, f.Models)
	}
	if err := c.DeleteModel(ctx, "wd"); !errors.As(err, &se) || se.Status != http.StatusNotFound {
		t.Errorf("removing a model twice: %v", err)
	}
}

func TestClientSendsTheRegistryBundleThroughTheFake(t *testing.T) {
	f, c := fakeServer(t)
	ctx := context.Background()
	var se *worker.StatusError
	if err := c.PutRegistry(ctx, []byte(`{}`)); !errors.As(err, &se) || se.Status != http.StatusNotFound {
		t.Errorf("a worker without the route: %v", err)
	}
	var got []byte
	f.Mu.Lock()
	f.Registry = func(b []byte) error {
		if string(b) == "bad" {
			return errors.New("the registry's signature does not match")
		}
		got = b
		f.Catalog = append(f.Catalog, worker.CatalogEntry{Name: "new"})
		return nil
	}
	f.Mu.Unlock()
	if err := c.PutRegistry(ctx, []byte(`{"files":{}}`)); err != nil || string(got) != `{"files":{}}` {
		t.Fatalf("put: %v, got %q", err, got)
	}
	if cat, err := c.Catalog(ctx); err != nil || len(cat) != 1 || cat[0].Name != "new" {
		t.Errorf("catalog after the bundle = %+v, %v", cat, err)
	}
	if err := c.PutRegistry(ctx, []byte("bad")); !errors.As(err, &se) || se.Status != http.StatusUnprocessableEntity || se.Code != worker.CodeBadManifest {
		t.Errorf("a refused bundle: %v", err)
	}
}

func upscalerFake(t *testing.T) (*Fake, *worker.Client) {
	t.Helper()
	f, c := fakeServer(t)
	f.Mu.Lock()
	defer f.Mu.Unlock()
	f.Info.Tasks = append(f.Info.Tasks, worker.TaskUpscale)
	f.Info.Loaded = []string{"up", "wd"}
	f.Models = append(f.Models, worker.Model{Name: "up", Kind: worker.KindUpscaler, Scale: 2, Ready: true})
	f.Catalog = []worker.CatalogEntry{{Name: "wd"}, {Name: "up", Kind: worker.KindUpscaler, Scale: 2}}
	return f, c
}

func TestOnlyACallThatAsksForKindsSeesAnUpscaler(t *testing.T) {
	_, c := upscalerFake(t)
	for path, want := range map[string]int{
		worker.PathInfo: 0, worker.PathModels: 0, worker.PathCatalog: 0, worker.PathModels + "?kinds=": 0, worker.PathModels + "?kinds=embedder": 0,
		worker.PathInfo + "?kinds=upscaler": 2, worker.PathModels + "?kinds=embedder,upscaler": 1, worker.PathCatalog + "?kinds=upscaler": 1,
	} {
		req, _ := http.NewRequest(http.MethodGet, c.BaseURL+path, nil)
		req.Header.Set("Authorization", "Bearer tok")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var body bytes.Buffer
		_, _ = body.ReadFrom(resp.Body)
		_ = resp.Body.Close()
		if got := strings.Count(body.String(), `"up"`) + strings.Count(body.String(), `"`+worker.TaskUpscale+`"`); got != want {
			t.Errorf("%s names the upscaler %d times, want %d: %s", path, got, want, &body)
		}
	}
	ms, err := c.Models(context.Background())
	if err != nil || len(ms) != 2 || ms[1].Kind != worker.KindUpscaler || ms[1].Scale != 2 {
		t.Errorf("the client's models = %+v, %v", ms, err)
	}
}

func TestClientUpscalesThroughTheFake(t *testing.T) {
	f, c := upscalerFake(t)
	ctx := context.Background()
	src := opaque(5, 3)
	job, err := c.Upscale(ctx, worker.UpscaleRequest{Model: "up", Priority: worker.PriorityInteractive}, pngOf(t, src))
	if err != nil {
		t.Fatal(err)
	}
	if p, err := c.UpscaleProgress(ctx, job.ID); err != nil || p.Done != p.Total || p.Total == 0 {
		t.Errorf("progress = %+v, %v", p, err)
	}
	body, size, err := c.UpscaleResult(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	out, err := png.Decode(body)
	_ = body.Close()
	if err != nil || out.Bounds().Dx() != 10 || out.Bounds().Dy() != 6 || out.At(9, 5) != src.At(4, 2) || size != int64(len(f.Upscales[0].PNG)) {
		t.Errorf("result %v of %d bytes, %v", out.Bounds(), size, err)
	}
	if got := f.Upscales[0].Request; got != (worker.UpscaleRequest{Model: "up", Priority: worker.PriorityInteractive}) {
		t.Errorf("the worker got %+v", got)
	}

	var se *worker.StatusError
	gone := func(what string, err error) {
		t.Helper()
		if !errors.As(err, &se) || se.Status != http.StatusNotFound || se.Code != worker.CodeJobGone {
			t.Errorf("%s: %v", what, err)
		}
	}
	if err := c.DeleteUpscale(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	_, err = c.UpscaleProgress(ctx, job.ID)
	gone("progress once deleted", err)
	_, _, err = c.UpscaleResult(ctx, job.ID)
	gone("result once deleted", err)
	gone("deleting twice", c.DeleteUpscale(ctx, job.ID))

	f.Mu.Lock()
	f.HoldUpscales = true
	f.Mu.Unlock()
	if job, err = c.Upscale(ctx, worker.UpscaleRequest{Model: "up"}, pngOf(t, src)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.UpscaleResult(ctx, job.ID); !errors.As(err, &se) || se.Status != http.StatusConflict || se.Code != worker.CodeNotDone {
		t.Errorf("result of one still running: %v", err)
	}
}

func TestAnUpscaleCallIsRefusedBeforeItsFrameIsDecoded(t *testing.T) {
	_, c := upscalerFake(t)
	gray := image.NewGray(image.Rect(0, 0, 4, 4))
	for _, tc := range []struct {
		name   string
		model  string
		frame  []byte
		status int
		code   string
	}{
		{"a tagger", "wd", pngOf(t, opaque(4, 4)), http.StatusNotFound, worker.CodeUnknownModel},
		{"a model the worker lacks", "nope", pngOf(t, opaque(4, 4)), http.StatusNotFound, worker.CodeUnknownModel},
		{"no model", "", pngOf(t, opaque(4, 4)), http.StatusBadRequest, worker.CodeBadRequest},
		{"no PNG", "up", []byte("frame"), http.StatusBadRequest, worker.CodeBadRequest},
		{"no RGB", "up", pngOf(t, gray), http.StatusBadRequest, worker.CodeBadRequest},
		{"a side over the limit", "up", pngOf(t, opaque(worker.MaxUpscaleSide/2+1, 1)), http.StatusRequestEntityTooLarge, worker.CodeTooLarge},
		{"too many bytes", "up", make([]byte, 4*(worker.MaxUpscaleSide/2)*(worker.MaxUpscaleSide/2)), http.StatusRequestEntityTooLarge, worker.CodeTooLarge},
	} {
		var se *worker.StatusError
		if _, err := c.Upscale(context.Background(), worker.UpscaleRequest{Model: tc.model}, tc.frame); !errors.As(err, &se) || se.Status != tc.status || se.Code != tc.code {
			t.Errorf("%s: %v, want %d %s", tc.name, err, tc.status, tc.code)
		}
	}
	for _, tc := range []struct {
		w, h, scale int
		fits        bool
	}{
		{2048, 2048, 4, true}, {2049, 1, 4, false}, {1, 2049, 4, false}, {4096, 4096, 2, true}, {1, 4097, 2, false}, {0, 5, 4, false}, {5, 5, 0, false},
	} {
		if got := worker.UpscaleFits(tc.w, tc.h, tc.scale); got != tc.fits {
			t.Errorf("UpscaleFits(%d, %d, %d) = %v", tc.w, tc.h, tc.scale, got)
		}
	}
}

func pngOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func opaque(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = byte(i * 7)
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	return img
}
