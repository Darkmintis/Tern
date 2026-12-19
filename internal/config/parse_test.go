package config_test

import (
	"testing"

	"github.com/darkmintis/Tern/internal/config"
)

func TestParseDSL_ReleaseLane(t *testing.T) {
	src := `
# sample
lane release:
  build android release
  build ios release
  sign android with keystore env:ANDROID_KEYSTORE
  sign ios with cert env:IOS_CERT
  upload android to play_store track:internal
  upload ios to testflight

lane build_only:
  build android debug
`
	cfg, err := config.ParseDSL(src)
	if err != nil {
		t.Fatal(err)
	}
	rel, ok := cfg.Lane("release")
	if !ok {
		t.Fatal("missing release lane")
	}
	if len(rel.Steps) != 6 {
		t.Fatalf("want 6 steps, got %d", len(rel.Steps))
	}
	if rel.Steps[0].Kind != config.StepBuild || rel.Steps[0].Platform != config.PlatformAndroid {
		t.Fatalf("step0: %+v", rel.Steps[0])
	}
	if rel.Steps[2].EnvRef != "ANDROID_KEYSTORE" {
		t.Fatalf("sign env: %+v", rel.Steps[2])
	}
	if rel.Steps[4].Track != "internal" {
		t.Fatalf("track: %+v", rel.Steps[4])
	}
}

func TestParseDSL_UnknownStep(t *testing.T) {
	_, err := config.ParseDSL("lane x:\n  freestyle everything\n")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseDSL_Phase15Steps(t *testing.T) {
	src := `
lane release:
  sync_certs pull repo:env:CERT_REPO
  bump version patch
  tag git prefix:v
  notify slack env:SLACK_WEBHOOK
`
	cfg, err := config.ParseDSL(src)
	if err != nil {
		t.Fatal(err)
	}
	lane := cfg.Lanes["release"]
	if lane.Steps[0].Kind != config.StepSyncCerts || lane.Steps[0].EnvRef != "CERT_REPO" {
		t.Fatalf("sync: %+v", lane.Steps[0])
	}
	if lane.Steps[1].BumpLevel != config.BumpPatch {
		t.Fatalf("bump: %+v", lane.Steps[1])
	}
	if lane.Steps[2].TagPrefix != "v" {
		t.Fatalf("tag: %+v", lane.Steps[2])
	}
}

func TestParseYAML(t *testing.T) {
	data := []byte(`
lanes:
  release:
    - build:
        platform: android
        mode: release
    - upload:
        platform: android
        to: play_store
        track: internal
`)
	cfg, err := config.ParseYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	lane := cfg.Lanes["release"]
	if len(lane.Steps) != 2 {
		t.Fatalf("steps: %d", len(lane.Steps))
	}
	if lane.Steps[1].Track != "internal" {
		t.Fatalf("%+v", lane.Steps[1])
	}
}

func TestParseDSL_ShipAndArtifactKind(t *testing.T) {
	src := `
lane release:
  build android release aab
  build android release apk
  ship android from last to play_store track:internal
`
	cfg, err := config.ParseDSL(src)
	if err != nil {
		t.Fatal(err)
	}
	lane := cfg.Lanes["release"]
	if lane.Steps[0].ArtifactKind != config.ArtifactAAB {
		t.Fatalf("aab: %+v", lane.Steps[0])
	}
	if lane.Steps[1].ArtifactKind != config.ArtifactAPK {
		t.Fatalf("apk: %+v", lane.Steps[1])
	}
	if lane.Steps[2].Kind != config.StepShip || lane.Steps[2].ShipFrom != "last" {
		t.Fatalf("ship: %+v", lane.Steps[2])
	}
}

func TestParseDSL_ReleaseNameAndNotes(t *testing.T) {
	src := `
lane release:
  upload android to play_store track:beta release_name:version_build notes:"Bug fixes and performance improvements."
  ship android from last to play_store notes:file:NOTES.md release_name:"Hotfix"
  upload android to play_store notes:none release_name:none
`
	cfg, err := config.ParseDSL(src)
	if err != nil {
		t.Fatal(err)
	}
	s0 := cfg.Lanes["release"].Steps[0]
	if s0.ReleaseNameStrategy != "version_build" || s0.NotesMode != "text" || s0.NotesText == "" {
		t.Fatalf("%+v", s0)
	}
	s1 := cfg.Lanes["release"].Steps[1]
	if s1.ReleaseNameStrategy != "custom" || s1.ReleaseNameCustom != "Hotfix" || s1.NotesFile != "NOTES.md" {
		t.Fatalf("%+v", s1)
	}
	s2 := cfg.Lanes["release"].Steps[2]
	if s2.ReleaseNameStrategy != "none" || s2.NotesMode != "none" {
		t.Fatalf("%+v", s2)
	}
}

func TestParseDSL_FlavorSchemeRollout(t *testing.T) {
	src := `
lane release:
  build android release flavor:prod
  build ios release scheme:Runner
  upload android to play_store track:production rollout:10
  ship android from last to play_store track:beta rollout:0.25
`
	cfg, err := config.ParseDSL(src)
	if err != nil {
		t.Fatal(err)
	}
	steps := cfg.Lanes["release"].Steps
	if steps[0].Flavor != "prod" {
		t.Fatalf("flavor: %+v", steps[0])
	}
	if steps[1].Scheme != "Runner" {
		t.Fatalf("scheme: %+v", steps[1])
	}
	if steps[2].Rollout != 0.1 {
		t.Fatalf("rollout 10%%: %+v", steps[2])
	}
	if steps[3].Rollout != 0.25 {
		t.Fatalf("rollout 0.25: %+v", steps[3])
	}
}

func TestParseDSL_TableDriven(t *testing.T) {
	cases := []struct {
		name    string
		line    string
		wantErr bool
		kind    config.StepKind
	}{
		{"build ok", "build ios debug", false, config.StepBuild},
		{"build bad mode", "build ios shipping", true, ""},
		{"sign ok", "sign ios with cert env:IOS_CERT", false, config.StepSign},
		{"sign no env", "sign ios with cert IOS_CERT", true, ""},
		{"upload ok", "upload ios to testflight", false, config.StepUpload},
		{"commit ok", "commit message:\"release: v$version\" all:true", false, config.StepCommit},
		{"unknown", "deploy production", true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := "lane t:\n  " + tc.line + "\n"
			cfg, err := config.ParseDSL(src)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Lanes["t"].Steps[0].Kind != tc.kind {
				t.Fatalf("got %+v", cfg.Lanes["t"].Steps[0])
			}
		})
	}
}

func TestParseDSL_CommitAll(t *testing.T) {
	cfg, err := config.ParseDSL("lane t:\n  commit message:\"release: v$version\" all:true\n")
	if err != nil {
		t.Fatal(err)
	}
	s := cfg.Lanes["t"].Steps[0]
	if s.Kind != config.StepCommit || s.CommitMsg != "release: v$version" || !s.CommitAll {
		t.Fatalf("got %+v", s)
	}
}

func TestParseYAML_CommitAll(t *testing.T) {
	src := []byte(`
lanes:
  t:
    - commit:
        message: "release: v$version"
        all: true
`)
	cfg, err := config.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	s := cfg.Lanes["t"].Steps[0]
	if s.Kind != config.StepCommit || s.CommitMsg != "release: v$version" || !s.CommitAll {
		t.Fatalf("got %+v", s)
	}
}

func TestParseDSL_CommitOptionsStrict(t *testing.T) {
	for _, line := range []string{
		`commit all:maybe`,
		`commit message:"release: v$version" all:ture`,
		`commit message:"release: v$version" bogus:y`,
	} {
		if _, err := config.ParseDSL("lane t:\n  " + line + "\n"); err == nil {
			t.Fatalf("expected error for %q", line)
		}
	}
	for _, line := range []string{`commit all:false`, `commit all:true`, `commit all:1`, `commit all:no`} {
		if _, err := config.ParseDSL("lane t:\n  " + line + "\n"); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
	}
}
