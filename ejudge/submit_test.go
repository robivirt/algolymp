package ejudge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSubmitRun(t *testing.T) {
	file := filepath.Join(t.TempDir(), "example.py")
	if err := os.WriteFile(file, []byte("print(1)"), 0600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/new-master" || r.Method != "POST" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		for key, value := range map[string]string{
			"action": "40", "SID": "sid", "json": "1", "lang_id": "64",
			"text_form": "print(1)", "is_visible": "",
		} {
			if r.FormValue(key) != value {
				t.Errorf("unexpected value for %s", key)
			}
		}
		if r.FormValue("problem") != "5" {
			fmt.Fprintln(w, `{"ok":false}`)
			return
		}
		fmt.Fprintln(w, `{"ok":true,"result":{"run_id":0,"run_uuid":"ab8cc51e-cb05-4d1f-84cf-cf466fea2b11"}}`)
	}))
	defer srv.Close()
	client := NewEjudge(&Config{URL: srv.URL})
	run, err := client.SubmitRun("sid", 5, file, 64)
	if err != nil || run.File != file || run.Language != 64 || *run.RunID != 0 || run.RunUUID == "" {
		t.Fatalf("unexpected result %+v, %v", run, err)
	}
	if _, err := client.SubmitRun("sid", 6, file, 64); err == nil {
		t.Fatal("expected submission failure")
	}
}
