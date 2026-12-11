package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/tahacodes/terraform-provider-stalwart/internal/client"
)

func schemaServer(t *testing.T, schema []byte) *client.Client {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/jmap/session", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"apiUrl":          "/jmap",
			"primaryAccounts": map[string]string{"urn:ietf:params:jmap:core": "a"},
		})
	})
	mux.HandleFunc("/api/schema", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(schema)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	c, err := client.New(context.Background(), client.Config{Endpoint: server.URL, Username: "admin", Password: "secret"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return c
}

func TestCheckSchemaAcceptsTheGeneratedSchema(t *testing.T) {
	raw, err := os.ReadFile("../../schema/" + generatedSchemaVersion + ".json")
	if err != nil {
		t.Fatalf("reading generated schema: %v", err)
	}

	var diags diag.Diagnostics
	checkSchema(context.Background(), schemaServer(t, raw), "error", &diags)
	if diags.HasError() || diags.WarningsCount() > 0 {
		t.Fatalf("generated schema rejected: %v", diags)
	}
}

func TestCheckSchemaMismatch(t *testing.T) {
	c := schemaServer(t, []byte(`{"objects":{}}`))

	var errs diag.Diagnostics
	checkSchema(context.Background(), c, "error", &errs)
	if !errs.HasError() {
		t.Fatal("mismatch must be an error in mode error")
	}

	var warns diag.Diagnostics
	checkSchema(context.Background(), c, "warn", &warns)
	if warns.HasError() || warns.WarningsCount() != 1 {
		t.Fatalf("mismatch must be one warning in mode warn: %v", warns)
	}
}
