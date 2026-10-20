package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConsoleRequests(t *testing.T) {
	t.Setenv("AUTODL_TOKEN", "developer-must-not-be-used")
	t.Setenv("AUTODL_WEB_TOKEN", "web-test")
	for _, tc := range []struct {
		args               []string
		method, path, body string
	}{
		{[]string{"list", "--page", "2", "--page-size", "5"}, "POST", "/api/v1/instance", `{"page_index":2,"page_size":5,"status":[],"charge_type":[],"sub_name":"","unbind_sub_user":false}`},
		{[]string{"get", "normal-test"}, "GET", "/api/v1/instance/snapshot", ""},
		{[]string{"status", "normal-test"}, "GET", "/api/v1/instance/snapshot", ""},
		{[]string{"start", "normal-test"}, "POST", "/api/v1/instance/power_on", `{"instance_uuid":"normal-test"}`},
		{[]string{"start", "normal-test", "--mode", "non_gpu"}, "POST", "/api/v1/instance/power_on", `{"instance_uuid":"normal-test","payload":"non_gpu"}`},
		{[]string{"stop", "normal-test"}, "POST", "/api/v1/instance/power_off", `{"instance_uuid":"normal-test"}`},
		{[]string{"release", "normal-test", "--yes"}, "POST", "/api/v1/instance/release", `{"instance_uuid":"normal-test"}`},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			called := false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				if r.Method != tc.method || r.URL.Path != tc.path || r.Header.Get("Authorization") != "web-test" {
					t.Error("incorrect console routing or credential")
				}
				body, _ := io.ReadAll(r.Body)
				if tc.method == "GET" {
					if r.URL.Query().Get("instance_uuid") != "normal-test" || len(body) != 0 {
						t.Error("console GET must use query parameters and no body")
					}
				} else {
					var got, want any
					_ = json.Unmarshal(body, &got)
					_ = json.Unmarshal([]byte(tc.body), &want)
					gb, _ := json.Marshal(got)
					wb, _ := json.Marshal(want)
					if !bytes.Equal(gb, wb) {
						t.Errorf("got %s want %s", gb, wb)
					}
				}
				io.WriteString(w, `{"code":"Success","data":{"status":"running","root_password":"secret"},"request_id":"console-test"}`)
			}))
			defer server.Close()
			args := append([]string{"container"}, tc.args...)
			args = append(args, "--base-url", server.URL, "--json")
			code, out, err := run(t, args...)
			if code != 0 || !called {
				t.Fatalf("code=%d out=%s err=%s", code, out, err)
			}
			if tc.args[0] == "status" && (strings.Contains(out, "secret") || !strings.Contains(out, `"data":"running"`)) {
				t.Fatalf("status leaked snapshot: %s", out)
			}
		})
	}
}

func TestConsoleValidationAndPreview(t *testing.T) {
	for _, args := range [][]string{
		{"container", "release", "normal-test"},
		{"container", "start", "normal-test", "--mode", "invalid"},
		{"container", "get", "pro-test"},
		{"container", "list", "--page", "0"},
	} {
		if code, _, err := run(t, args...); code != 2 {
			t.Fatalf("%v: %d %s", args, code, err)
		}
	}
	code, out, err := run(t, "container", "get", "normal &test", "--dry-run")
	if code != 0 || !strings.Contains(out, "https://www.autodl.com/api/v1/instance/snapshot?instance_uuid=normal+%26test") || !strings.Contains(out, `"body":null`) {
		t.Fatalf("preview: %d %s %s", code, out, err)
	}
}

func TestWebCredentialsAreIsolated(t *testing.T) {
	t.Setenv("AUTODL_TOKEN", "developer")
	t.Setenv("AUTODL_WEB_TOKEN", "")
	dev, web := &fakeStore{token: "developer"}, &fakeStore{}
	o := &options{store: dev, webStore: web}
	if _, err := o.resolveWebToken(); err == nil || dev.reads != 0 || web.reads != 1 {
		t.Fatal("developer credentials reused")
	}
	web.token = "saved-web"
	if token, err := o.resolveWebToken(); err != nil || token != "saved-web" {
		t.Fatal("web store not used")
	}
	t.Setenv("AUTODL_WEB_TOKEN", "env-web")
	if token, _ := o.resolveWebToken(); token != "env-web" {
		t.Fatal("environment not preferred")
	}
	o.webToken = "flag-web"
	if token, _ := o.resolveWebToken(); token != "flag-web" {
		t.Fatal("flag not preferred")
	}
	o.token = "developer-flag"
	if _, err := o.resolveWebToken(); err == nil {
		t.Fatal("developer token accepted")
	}
	o.token = ""
	set := o.tokenCommand(true)
	set.SetIn(strings.NewReader("new-web\n"))
	var out bytes.Buffer
	set.SetOut(&out)
	set.SetArgs(nil)
	if err := set.Execute(); err != nil || web.token != "new-web" || dev.writes != 0 || strings.Contains(out.String(), "new-web") {
		t.Fatal("web token persistence failed")
	}
}

func TestOrdinaryListTable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"code":"Success","data":{"list":[{"uuid":"normal-test","snapshot_gpu_alias_name":"RTX 4090","req_gpu_amount":1,"status":"shutdown","root_password":"secret"}],"page_index":1,"max_page":1,"result_total":1}}`)
	}))
	defer server.Close()
	code, out, err := run(t, "container", "list", "--web-token", "web", "--base-url", server.URL)
	if code != 0 || !strings.Contains(out, "RTX 4090") || strings.Contains(out, "secret") || !strings.Contains(out, "Page 1/1 (1 records)") {
		t.Fatalf("%d %s %s", code, out, err)
	}
}
