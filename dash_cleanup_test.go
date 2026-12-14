package media_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	media "github.com/anatolykoptev/go-media"
)

// Regression tests for #58: MergeDASH's rename-failure contract is
// (mergedPath, err) with the original videoPath already removed. Both
// pipeline callers must remove the returned mergedPath themselves —
// otherwise <videoPath>.merged.mp4 leaks in the temp dir with nothing
// pointing at it. The rename-failure shim is the one from
// TestMergeDASHRenameFailureReturnsMergedPath: it writes the muxed output,
// removes the input, then turns the input path into a non-empty directory so
// os.Rename onto it fails.

// Mutation: slides.go — delete the cleanupFile(merged) guard in
// processSlide's mergeDASH error branch → TestProcessSlides_DASHRenameFailureLeavesNoMergedFile
// finds one leaked *.merged.mp4 → RED.
func TestProcessSlides_DASHRenameFailureLeavesNoMergedFile(t *testing.T) {
	shimFFmpeg(t, `printf muxed > "$out"; rm -f "$video"; mkdir -p "$video/blocker"`)
	tmp := t.TempDir()
	audioSrc := filepath.Join(tmp, "audio.m4a")
	if err := os.WriteFile(audioSrc, []byte("placeholder"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := audioServer(t, audioSrc)
	p := media.NewProcessor(
		media.WithExtractor(&mockExtractor{name: "test", matches: true, media: slideMedia(
			media.Slide{Type: media.SlideTypeVideo, URL: srv.URL + "/slide0", AudioURL: srv.URL + "/audio.m4a"},
		)}),
		media.WithHTTPClient(srv.Client()),
	)

	res, err := p.Process(context.Background(), "https://test.com/p/1", media.Options{TempDir: tmp})
	if err == nil {
		t.Fatal("expected a *media.SlideError for the failed slide, got nil")
	}
	if _, ok := errors.AsType[*media.SlideError](err); !ok {
		t.Fatalf("err = %T, want *media.SlideError", err)
	}
	if res == nil || len(res.Slides) != 1 {
		t.Fatalf("res = %+v, want 1 slide", res)
	}
	if res.Slides[0].Err == nil {
		t.Fatal("Slides[0].Err = nil, want the dash merge error")
	}
	if !strings.Contains(res.Slides[0].Err.Error(), "dash merge") {
		t.Errorf("Slides[0].Err = %q, want it to mention the dash merge", res.Slides[0].Err)
	}
	if res.Slides[0].Path != "" {
		t.Errorf("Slides[0].Path = %q, want empty (the merged file must not be delivered)", res.Slides[0].Path)
	}
	matches, gerr := filepath.Glob(filepath.Join(tmp, "*.merged.mp4"))
	if gerr != nil {
		t.Fatal(gerr)
	}
	if len(matches) != 0 {
		t.Fatalf("merged file leaked in the temp dir: %v", matches)
	}
}

// Mutation: processor.go — delete the cleanupFile(merged) guard in
// downloadVideo's mergeDASH error branch →
// TestProcess_SingleVideoDASHRenameFailureLeavesNoMergedFile finds one
// leaked *.merged.mp4 → RED.
func TestProcess_SingleVideoDASHRenameFailureLeavesNoMergedFile(t *testing.T) {
	shimFFmpeg(t, `printf muxed > "$out"; rm -f "$video"; mkdir -p "$video/blocker"`)
	tmp := t.TempDir()
	audioSrc := filepath.Join(tmp, "audio.m4a")
	if err := os.WriteFile(audioSrc, []byte("placeholder"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := audioServer(t, audioSrc)
	p := media.NewProcessor(
		media.WithExtractor(&mockExtractor{name: "test", matches: true, media: &media.Media{
			Platform: "test", VideoURL: srv.URL + "/video.mp4", AudioURL: srv.URL + "/audio.m4a",
		}}),
		media.WithHTTPClient(srv.Client()),
	)

	res, err := p.Process(context.Background(), "https://test.com/post/1", media.Options{TempDir: tmp})
	if err == nil {
		t.Fatal("expected a dash merge error, got nil")
	}
	if !strings.Contains(err.Error(), "dash merge") {
		t.Fatalf("err = %q, want it to mention the dash merge", err)
	}
	if res != nil && res.VideoPath != "" {
		t.Errorf("VideoPath = %q, want empty (the merged file must not be delivered)", res.VideoPath)
	}
	matches, gerr := filepath.Glob(filepath.Join(tmp, "*.merged.mp4"))
	if gerr != nil {
		t.Fatal(gerr)
	}
	if len(matches) != 0 {
		t.Fatalf("merged file leaked in the temp dir: %v", matches)
	}
}
