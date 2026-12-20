package manifests_test

import (
	"testing"

	"github.com/deploymenttheory/go-lib-winget-pkgs/winget/services/manifests"
)

func TestInstallerLocale(t *testing.T) {
	manifest, err := manifests.ParseInstallerManifest([]byte(`
PackageIdentifier: Example.Editor
PackageVersion: "1.0"
InstallerLocale: en-US
InstallerType: msi
Installers:
- Architecture: x64
  InstallerUrl: https://example.org/editor.msi
- Architecture: x64
  InstallerUrl: https://example.org/editor.msi
  InstallerLocale: fr-FR
`))
	if err != nil {
		t.Fatal(err)
	}
	got := manifests.FlattenInstallers(manifest)
	if len(got) != 2 {
		t.Fatalf("expected two installers, got %d", len(got))
	}
	if got[0].InstallerLocale != "en-US" || got[1].InstallerLocale != "fr-FR" {
		t.Fatalf("expected default en-US and override fr-FR, got %q and %q", got[0].InstallerLocale, got[1].InstallerLocale)
	}
	manifest.InstallerLocale = ""
	if inherited := manifests.FlattenInstallers(manifest)[0].InstallerLocale; inherited != "" {
		t.Fatalf("unexpected inferred locale %q", inherited)
	}
}
