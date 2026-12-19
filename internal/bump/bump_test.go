package bump_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkmintis/Tern/internal/bump"
	"github.com/darkmintis/Tern/internal/config"
)

func TestBumpPubspec(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pubspec.yaml")
	_ = os.WriteFile(path, []byte("name: app\nversion: 1.2.3+4\n"), 0o644)
	res, err := bump.BumpVersion(dir, config.BumpPatch, false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "version: 1.2.4+") {
		t.Fatalf("got %s message=%s", data, res.Message)
	}
}

func TestBumpDryRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pubspec.yaml")
	orig := "name: app\nversion: 1.0.0+1\n"
	_ = os.WriteFile(path, []byte(orig), 0o644)
	_, err := bump.BumpVersion(dir, config.BumpMajor, true)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != orig {
		t.Fatal("dry-run mutated file")
	}
}

func TestBumpPastStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pubspec.yaml")
	_ = os.WriteFile(path, []byte("name: app\nversion: 1.2.3+9\n"), 0o644)
	res, err := bump.BumpPastStore(dir, 9, false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "version: 1.2.4+10") {
		t.Fatalf("got %s message=%s", data, res.Message)
	}
}

func TestBumpPastStoreJumpsAboveStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pubspec.yaml")
	_ = os.WriteFile(path, []byte("name: app\nversion: 1.0.0+2\n"), 0o644)
	_, err := bump.BumpPastStore(dir, 40, false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "version: 1.0.1+41") {
		t.Fatalf("got %s", data)
	}
}

func TestBumpGradleKts(t *testing.T) {
	dir := t.TempDir()
	android := filepath.Join(dir, "android", "app")
	_ = os.MkdirAll(android, 0o755)
	path := filepath.Join(android, "build.gradle.kts")
	_ = os.WriteFile(path, []byte(`android {
    defaultConfig {
        versionCode = 7
        versionName = "1.2.3"
    }
}
`), 0o644)
	res, err := bump.BumpVersion(dir, config.BumpPatch, false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	body := string(data)
	if !strings.Contains(body, `versionName = "1.2.4"`) || !strings.Contains(body, "versionCode = 8") {
		t.Fatalf("got %s message=%s", body, res.Message)
	}
}

func TestBumpGradleGroovy(t *testing.T) {
	dir := t.TempDir()
	android := filepath.Join(dir, "android", "app")
	_ = os.MkdirAll(android, 0o755)
	path := filepath.Join(android, "build.gradle")
	_ = os.WriteFile(path, []byte(`android {
    defaultConfig {
        versionCode 7
        versionName "1.2.3"
    }
}
`), 0o644)
	res, err := bump.BumpVersion(dir, config.BumpMinor, false)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `versionName "1.3.0"`) {
		t.Fatalf("got %s message=%s", data, res.Message)
	}
}

func TestTagName(t *testing.T) {
	if got := bump.TagName("v", "1.2.3+9"); got != "v1.2.3" {
		t.Fatalf("%q", got)
	}
	if got := bump.TagName("v", "version: 2.0.0+1"); got != "v2.0.0" {
		t.Fatalf("%q", got)
	}
}

func writeGradleKts(t *testing.T, body string) (dir, path string) {
	t.Helper()
	dir = t.TempDir()
	android := filepath.Join(dir, "android", "app")
	if err := os.MkdirAll(android, 0o755); err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(android, "build.gradle.kts")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, path
}

func TestBumpGradleKtsRefusesMultipleVersionNames(t *testing.T) {
	dir, path := writeGradleKts(t, `android {
    defaultConfig {
        versionCode = 7
        versionName = "1.2.3"
    }
    productFlavors {
        create("free") {
            versionCode = 70
            versionName = "1.2.3"
        }
    }
}
`)
	_, err := bump.BumpVersion(dir, config.BumpPatch, false)
	if err == nil || !strings.Contains(err.Error(), "multiple versionName") {
		t.Fatalf("got %v", err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `versionName = "1.2.3"`) || !strings.Contains(string(data), "versionCode = 70") {
		t.Fatalf("file must be unchanged on refusal: %s", data)
	}
}

func TestBumpGradleKtsRefusesMultipleVersionCodes(t *testing.T) {
	dir, _ := writeGradleKts(t, `android {
    defaultConfig {
        versionCode = 7
        versionName = "1.2.3"
    }
    productFlavors {
        create("free") { versionCode = 70 }
    }
}
`)
	_, err := bump.BumpVersion(dir, config.BumpPatch, false)
	if err == nil || !strings.Contains(err.Error(), "multiple versionCode") {
		t.Fatalf("got %v", err)
	}
}

func TestBumpGradleKtsRejectsNonSemverName(t *testing.T) {
	dir, _ := writeGradleKts(t, `android {
    defaultConfig {
        versionCode = 7
        versionName = "1.2.3-beta"
    }
}
`)
	_, err := bump.BumpVersion(dir, config.BumpPatch, false)
	if err == nil || !strings.Contains(err.Error(), "unsupported versionName") {
		t.Fatalf("got %v", err)
	}
}

func TestBumpGradleKtsHandlesVersionCodeBeforeVersionName(t *testing.T) {
	dir, path := writeGradleKts(t, `android {
    defaultConfig {
        versionCode = 7
        versionName = "1.2.3"
        applicationId = "com.example.app"
    }
}
`)
	if _, err := bump.BumpVersion(dir, config.BumpMinor, false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	body := string(data)
	if !strings.Contains(body, "versionCode = 8") || !strings.Contains(body, `versionName = "1.3.0"`) ||
		!strings.Contains(body, `applicationId = "com.example.app"`) {
		t.Fatalf("got %s", body)
	}
}
