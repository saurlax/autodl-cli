package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/saurlax/autodl-cli/internal/api"
	"github.com/saurlax/autodl-cli/internal/config"
	"github.com/spf13/cobra"
)

// Ordinary containers use the console API, not the developer API used by Pro.
// Keep this explicitly selected and keep its credentials separate.
func (o *options) containerCommand() *cobra.Command {
	cmd := group("container", "Manage ordinary (non-Pro) containers (experimental).", "Use AutoDL's undocumented console API for existing ordinary containers.\nRequires a web login token, separately saved with 'config set-web-token' or AUTODL_WEB_TOKEN.\nConsole endpoints may change. Start incurs charges; release permanently deletes data.")
	cmd.PersistentFlags().StringVar(&o.webToken, "web-token", "", "Web login token (overrides AUTODL_WEB_TOKEN and saved web credentials)")
	mark := func(c *cobra.Command) *cobra.Command {
		c.Annotations = map[string]string{"web-api": "true"}
		return c
	}
	var page, size int
	list := o.command("list", "List ordinary containers.", "List one page of ordinary containers. Connection credentials are omitted from table output; --json may include them.", "autodl container list --page 1 --page-size 20", 0, func(_ *cobra.Command, _ []string) (string, string, any, error) {
		if page < 1 || size < 1 {
			return "", "", nil, invalid("--page and --page-size must be positive")
		}
		return "POST", "/api/v1/instance", map[string]any{"page_index": page, "page_size": size, "status": []string{}, "charge_type": []string{}, "sub_name": "", "unbind_sub_user": false}, nil
	})
	list.Flags().IntVar(&page, "page", 1, "Page number (starting at 1)")
	list.Flags().IntVar(&size, "page-size", 20, "Records per page (positive integer)")
	cmd.AddCommand(mark(list))
	for _, spec := range []struct{ use, short, method, path string }{
		{"get INSTANCE_ID", "Show ordinary container snapshot, including credentials.", "GET", "snapshot"},
		{"status INSTANCE_ID", "Show ordinary container lifecycle status.", "GET", "snapshot"},
		{"stop INSTANCE_ID", "Power off an ordinary container.", "POST", "power_off"},
	} {
		cmd.AddCommand(mark(o.command(spec.use, spec.short, spec.short+"\nUses the experimental console API. Snapshot output contains sensitive connection credentials.", "autodl container "+strings.Fields(spec.use)[0]+" YOUR_INSTANCE_ID", 1, func(_ *cobra.Command, args []string) (string, string, any, error) {
			if strings.HasPrefix(args[0], "pro-") {
				return "", "", nil, invalid("use 'instance' commands for Pro instances")
			}
			return spec.method, "/api/v1/instance/" + spec.path, map[string]any{"instance_uuid": args[0]}, nil
		})))
	}
	var mode string
	start := o.command("start INSTANCE_ID", "Power on an ordinary container.", "Start an existing ordinary container. GPU mode is the default; --mode non_gpu boots without GPUs. Billing follows the console's rules.", "autodl container start YOUR_INSTANCE_ID --mode non_gpu", 1, func(_ *cobra.Command, args []string) (string, string, any, error) {
		if mode != "gpu" && mode != "non_gpu" {
			return "", "", nil, invalid("--mode must be gpu or non_gpu")
		}
		if strings.HasPrefix(args[0], "pro-") {
			return "", "", nil, invalid("use 'instance' commands for Pro instances")
		}
		body := map[string]any{"instance_uuid": args[0]}
		// The current console omits payload for normal GPU startup.
		if mode == "non_gpu" {
			body["payload"] = mode
		}
		return "POST", "/api/v1/instance/power_on", body, nil
	})
	start.Flags().StringVar(&mode, "mode", "gpu", "Startup mode: gpu or non_gpu")
	var yes bool
	release := o.command("release INSTANCE_ID", "Permanently release an ordinary container.", "Permanently delete the instance and its disks. Stop it first.\nRequires --yes for live requests; --dry-run previews without it.", "autodl container release YOUR_INSTANCE_ID --yes", 1, func(_ *cobra.Command, args []string) (string, string, any, error) {
		if !yes && !o.dryRun {
			return "", "", nil, invalid("release permanently deletes data; pass --yes to proceed")
		}
		if strings.HasPrefix(args[0], "pro-") {
			return "", "", nil, invalid("use 'instance' commands for Pro instances")
		}
		return "POST", "/api/v1/instance/release", map[string]any{"instance_uuid": args[0]}, nil
	})
	release.Flags().BoolVarP(&yes, "yes", "y", false, "Confirm permanent deletion")
	cmd.AddCommand(mark(start), mark(release))
	return cmd
}

func webQuery(body any) url.Values {
	values := url.Values{}
	for key, value := range body.(map[string]any) {
		values.Set(key, fmt.Sprint(value))
	}
	return values
}

func (o *options) resolveWebToken() (string, error) {
	if strings.TrimSpace(o.token) != "" {
		return "", invalid("ordinary containers require --web-token, not --token")
	}
	if token := strings.TrimSpace(o.webToken); token != "" {
		return token, nil
	}
	if token := strings.TrimSpace(os.Getenv("AUTODL_WEB_TOKEN")); token != "" {
		return token, nil
	}
	var token string
	var err error
	if o.configPath != "" {
		token, err = config.Token(o.configPath)
	} else {
		token, err = o.webStore.Get()
	}
	if err != nil {
		return "", fmt.Errorf("cannot read web credentials; use AUTODL_WEB_TOKEN or an explicit --config file")
	}
	if token = strings.TrimSpace(token); token == "" {
		return "", fmt.Errorf("no web login token; run 'autodl config set-web-token' or set AUTODL_WEB_TOKEN; a developer token cannot be used")
	}
	return token, nil
}

func renderWebStatus(out io.Writer, resp *api.Response, raw bool) error {
	var snapshot struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(resp.Data, &snapshot); err != nil || snapshot.Status == "" {
		return fmt.Errorf("console snapshot has no status; inspect 'container get' (output contains credentials)")
	}
	resp.Data, _ = json.Marshal(snapshot.Status)
	if raw {
		return json.NewEncoder(out).Encode(resp)
	}
	_, err := fmt.Fprintln(out, snapshot.Status)
	return err
}
