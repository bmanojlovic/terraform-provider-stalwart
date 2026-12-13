#!/bin/bash
# Export the provider schema (`providers schema -json`) for tfplugindocs.
# Works with Terraform and OpenTofu: the provider source carries the full
# registry.terraform.io address, which OpenTofu would otherwise replace with
# registry.opentofu.org. tfplugindocs looks the schema up under
# registry.terraform.io/hashicorp/<name>.
#
# usage: provider-schema.sh OUTPUT.json   (TF=tofu to pick the CLI)
set -euo pipefail
OUT=$(realpath -m "$1")
mkdir -p "$(dirname "$OUT")"
TF=${TF:-terraform}
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
P=$T/plugins/registry.terraform.io/hashicorp/stalwart/0.0.1/$(go env GOOS)_$(go env GOARCH)
mkdir -p "$P"
go build -o "$P/terraform-provider-stalwart" .
cat > "$T/main.tf" <<'TF'
terraform {
  required_providers {
    stalwart = { source = "registry.terraform.io/hashicorp/stalwart" }
  }
}
TF
(cd "$T" && "$TF" init -no-color -input=false -backend=false -plugin-dir=./plugins >/dev/null \
  && "$TF" providers schema -json > "$OUT")
