package worker

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func tagBody(t *testing.T, req TagRequest, frames [][]byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	ctype, err := WriteTag(&body, req, frames)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, PathTag, &body)
	r.Header.Set("Content-Type", ctype)
	return r
}

func TestTagBodyRoundTrips(t *testing.T) {
	frames := [][]byte{bytes.Repeat([]byte{1}, 12), bytes.Repeat([]byte{2}, 12)}
	req := TagRequest{Models: []string{"a", "b"}, Priority: PriorityBatch, Frames: FrameSpec{Format: FormatRGB8, Size: 2, Count: 2}}
	got, gotFrames, err := ReadTag(tagBody(t, req, frames))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(req) || !slices.EqualFunc(gotFrames, frames, bytes.Equal) {
		t.Errorf("read %+v %v, want %+v %v", got, gotFrames, req, frames)
	}
}

func TestReadTagRefusesFramesThatDoNotMatchTheSpec(t *testing.T) {
	spec := FrameSpec{Format: FormatRGB8, Size: 2, Count: 2}
	for _, tc := range []struct {
		name   string
		req    TagRequest
		frames [][]byte
	}{
		{"short", TagRequest{Models: []string{"a"}, Frames: spec}, [][]byte{make([]byte, 12)}},
		{"long", TagRequest{Models: []string{"a"}, Frames: spec}, [][]byte{make([]byte, 12), make([]byte, 13)}},
		{"unknown format", TagRequest{Models: []string{"a"}, Frames: FrameSpec{Format: "jpeg", Size: 2, Count: 1}}, [][]byte{make([]byte, 12)}},
		{"too many", TagRequest{Models: []string{"a"}, Frames: FrameSpec{Format: FormatRGB8, Size: 1, Count: maxFrames + 1}}, [][]byte{make([]byte, 3*(maxFrames+1))}},
		{"too large", TagRequest{Models: []string{"a"}, Frames: FrameSpec{Format: FormatRGB8, Size: maxSize + 1, Count: 1}}, nil},
		{"no model", TagRequest{Frames: spec}, [][]byte{make([]byte, 24)}},
	} {
		if _, _, err := ReadTag(tagBody(t, tc.req, tc.frames)); err == nil {
			t.Errorf("%s: read without an error", tc.name)
		}
	}
}

func TestSparseKeepsWhatAggregationCounts(t *testing.T) {
	got := Sparse([]float32{0.0009, 0.001, float32(math.NaN()), 0.5, 0})
	if fmt.Sprint(got.I, got.S) != "[1 3] [0.001 0.5]" {
		t.Errorf("sparse = %v %v", got.I, got.S)
	}
}

func TestTagBodyRoundTripsAsPNG(t *testing.T) {
	const size = 16
	frames := make([][]byte, 3)
	for k := range frames {
		frames[k] = make([]byte, size*size*3)
		for i := range frames[k] {
			frames[k][i] = byte(i*7 + k*31)
		}
	}
	req := TagRequest{Models: []string{"a"}, Priority: PriorityBatch, Frames: FrameSpec{Format: FormatPNG, Size: size, Count: len(frames)}}
	got, gotFrames, err := ReadTag(tagBody(t, req, frames))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != fmt.Sprint(req) || !slices.EqualFunc(gotFrames, frames, bytes.Equal) {
		t.Errorf("the frames did not come back as the pixels sent")
	}
	flat := [][]byte{bytes.Repeat([]byte{255}, size*size*3)}
	var raw, packed bytes.Buffer
	if _, err := WriteTag(&raw, TagRequest{Models: []string{"a"}, Frames: FrameSpec{Format: FormatRGB8, Size: size, Count: 1}}, flat); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteTag(&packed, TagRequest{Models: []string{"a"}, Frames: FrameSpec{Format: FormatPNG, Size: size, Count: 1}}, flat); err != nil {
		t.Fatal(err)
	}
	if packed.Len() >= raw.Len() {
		t.Errorf("a flat frame took %d bytes as PNG, %d raw", packed.Len(), raw.Len())
	}
}

func rawTagBody(t *testing.T, req TagRequest, payload []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	head := textproto.MIMEHeader{}
	head.Set("Content-Disposition", `form-data; name="`+partRequest+`"`)
	pw, _ := mw.CreatePart(head)
	if err := json.NewEncoder(pw).Encode(req); err != nil {
		t.Fatal(err)
	}
	head = textproto.MIMEHeader{}
	head.Set("Content-Disposition", `form-data; name="`+partFrames+`"`)
	pw, _ = mw.CreatePart(head)
	_, _ = pw.Write(payload)
	_ = mw.Close()
	r := httptest.NewRequest(http.MethodPost, PathTag, &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	return r
}

func TestReadTagRefusesAPNGThatIsNotTheFrameNamed(t *testing.T) {
	encode := func(img image.Image) []byte {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	framed := func(b []byte) []byte {
		return append(binary.BigEndian.AppendUint32(nil, uint32(len(b))), b...)
	}
	good := encode(image.NewNRGBA(image.Rect(0, 0, 4, 4)))
	req := TagRequest{Models: []string{"a"}, Frames: FrameSpec{Format: FormatPNG, Size: 4, Count: 1}}
	for _, tc := range []struct {
		name    string
		payload []byte
	}{
		{"no length", nil},
		{"cut short", framed(good)[:len(good)]},
		{"not a png", framed(bytes.Repeat([]byte{9}, 40))},
		{"another size", framed(encode(image.NewNRGBA(image.Rect(0, 0, 8, 8))))},
		{"sixteen bits", framed(encode(image.NewNRGBA64(image.Rect(0, 0, 4, 4))))},
		{"a length over the bound", append(binary.BigEndian.AppendUint32(nil, uint32(pngBound(16)+1)), good...)},
		{"a second frame", append(framed(good), framed(good)...)},
	} {
		if _, _, err := ReadTag(rawTagBody(t, req, tc.payload)); err == nil {
			t.Errorf("%s: read without an error", tc.name)
		}
	}
	if _, _, err := ReadTag(rawTagBody(t, req, framed(good))); err != nil {
		t.Errorf("a well-formed frame was refused: %v", err)
	}
}

func TestClientSendsTheWorkersTokenBesideAGatewaysKey(t *testing.T) {
	var auth, own string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, own = r.Header.Get("Authorization"), BearerToken(r)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: "worker-token"}
	if _, err := c.Info(context.Background()); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer worker-token" || own != "worker-token" {
		t.Errorf("without a gateway: Authorization %q, token read %q", auth, own)
	}
	c.Gateway = "gateway-key"
	if _, err := c.Info(context.Background()); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer gateway-key" || own != "worker-token" {
		t.Errorf("behind a gateway: Authorization %q, token read %q", auth, own)
	}
}

func TestAModelFileReadsAsItsCatalogEntry(t *testing.T) {
	data := []byte(`{"version": 1, "description": "A tagger", "by": "someone", "files": [{"url": "https://x/m.onnx", "filename": "model.onnx", "size": 5, "sha256": "ab"}], "gated": true, "default_threshold": 0.35, "default_thresholds": {"character": 0.5}, "default_top_k": {"general": 40}}`)
	var m ModelFile
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	got := m.Entry("wd")
	want := CatalogEntry{Name: "wd", Description: "A tagger", Files: []CatalogFile{{URL: "https://x/m.onnx", Filename: "model.onnx", Size: 5, SHA256: "ab"}},
		Gated: true, DefaultThreshold: 0.35, DefaultThresholds: map[string]float64{"character": 0.5}, DefaultTopK: map[string]int{"general": 40}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Entry = %+v, want %+v", got, want)
	}
}

func TestACatalogEntryCarriesTheHashesOfItsRegistryFiles(t *testing.T) {
	e := CatalogEntry{Name: "wd", Registry: map[string]string{"model.json": "ab", "dispatch_default.json": "cd"}}
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"registry":{"dispatch_default.json":"cd","model.json":"ab"}`) {
		t.Errorf("entry = %s", data)
	}
	var back CatalogEntry
	if err := json.Unmarshal(data, &back); err != nil || !reflect.DeepEqual(back.Registry, e.Registry) {
		t.Errorf("read back = %+v, %v", back, err)
	}
	if data, _ := json.Marshal(CatalogEntry{Name: "folder"}); strings.Contains(string(data), "registry") {
		t.Errorf("an entry without registry files = %s", data)
	}
}

func TestTheTaggersFilesKeepTheirForm(t *testing.T) {
	for want, doc := range map[string]any{
		`{"version":1,"rules":[{"source":"a","category":""},{"source":"b","category":"general","name":"c"}]}`: DispatchFile{Version: DispatchVersion, Rules: []Mapping{{Source: "a"}, {Source: "b", Category: "general", Name: "c"}}},
		`{"version":1,"profile":{"input_size":8}}`:                                                            ProfileFile{Version: ProfileVersion, Profile: json.RawMessage(`{"input_size":8}`)},
	} {
		if got, err := json.Marshal(doc); err != nil || string(got) != want {
			t.Errorf("written %s, %v; want %s", got, err, want)
		}
	}
}

func TestAnUpscalersKindAndScaleAreLeftOutOfATaggers(t *testing.T) {
	data, err := json.Marshal([]any{Model{Name: "wd", Kind: KindTagger}, CatalogEntry{Name: "wd"}, ModelFile{Version: 1}})
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"name":"wd","kind":"tagger","input":{"size":0,"fill":[0,0,0]},"labels":0,"ready":false},` +
		`{"name":"wd","description":"","files":null},` +
		`{"version":1,"description":"","by":"","files":null,"gated":false,"default_threshold":0}]`
	if string(data) != want {
		t.Errorf("a tagger's:\n got %s\nwant %s", data, want)
	}
	var m ModelFile
	if err := json.Unmarshal([]byte(`{"version": 1, "kind": "upscaler", "scale": 4, "description": "x4"}`), &m); err != nil {
		t.Fatal(err)
	}
	if e := m.Entry("up"); e.Kind != KindUpscaler || e.Scale != 4 {
		t.Errorf("entry = %+v", e)
	}
}

func TestAPluginsFileNamesTheModelsItDeclares(t *testing.T) {
	file := []byte(`{"format": 2, "asks": {"models": ["x4"]}, "adds": ["4x"], "models": [{"name": "x4", "kind": "upscaler", "scale": 4, "description": "x4", "by": "someone",
		"files": [{"url": "https://x/m.onnx", "filename": "model.onnx", "size": 5, "sha256": "ab"}], "gated": false}], "repo": "https://x/y"}`)
	got, err := PluginModels(file)
	if err != nil || len(got) != 1 || got[0].Name != "x4" {
		t.Fatalf("models = %+v, %v", got, err)
	}
	want := CatalogEntry{Name: "x4", Kind: KindUpscaler, Scale: 4, Description: "x4", Files: []CatalogFile{{URL: "https://x/m.onnx", Filename: "model.onnx", Size: 5, SHA256: "ab"}}}
	if e := got[0].ModelFile().Entry("x4"); !reflect.DeepEqual(e, want) {
		t.Errorf("entry = %+v, want %+v", e, want)
	}
	if m := got[0].ModelFile(); m.Version != 1 || m.By != "someone" {
		t.Errorf("its model.json = %+v", m)
	}
	written := `{"name":"x4","kind":"upscaler","scale":4,"description":"x4","by":"someone","files":[{"url":"https://x/m.onnx","filename":"model.onnx","size":5,"sha256":"ab"}],"gated":false}`
	if data, _ := json.Marshal(got[0]); string(data) != written {
		t.Errorf("written as %s", data)
	}
	if got, err := PluginModels([]byte(`{"format": 1, "asks": ["read"]}`)); err != nil || len(got) != 0 {
		t.Errorf("a plugin with none: %+v, %v", got, err)
	}
	if _, err := PluginModels([]byte("{")); err == nil {
		t.Error("a file that is not JSON was read")
	}
}

func TestTheTokenStaysOnTheWorkerCalled(t *testing.T) {
	followed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			followed = true
			return
		}
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	if _, err := (&Client{BaseURL: srv.URL, Token: "t", Gateway: "g"}).Info(t.Context()); err == nil || followed {
		t.Errorf("a redirect was followed: %v, %v", followed, err)
	}
}
