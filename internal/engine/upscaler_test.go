package engine

import (
	"testing"
)

// --- ParseScale tests ---

func TestParseScale(t *testing.T) {
	tests := []struct {
		input string
		want  float64
		err   bool
	}{
		{"2", 2.0, false},
		{"2x", 2.0, false},
		{"2X", 2.0, false},
		{"4", 4.0, false},
		{"4x", 4.0, false},
		{"2.5", 2.5, false},
		{"2.5x", 2.5, false},
		{"1", 1.0, false},
		{"0.5", 0.5, false},
		{"  3x  ", 3.0, false},
		// Errors
		{"0", 0, true},
		{"-1", 0, true},
		{"17", 0, true},
		{"abc", 0, true},
		{"", 0, true},
		{"2.5.5", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseScale(tt.input)
			if (err != nil) != tt.err {
				t.Errorf("ParseScale(%q) error = %v, wantErr %v", tt.input, err, tt.err)
				return
			}
			if !tt.err && got != tt.want {
				t.Errorf("ParseScale(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- ParseFilter tests ---

func TestParseFilter(t *testing.T) {
	tests := []struct {
		input string
		want  UpscaleFilter
		err   bool
	}{
		{"lanczos", FilterLanczos, false},
		{"LANCZOS", FilterLanczos, false},
		{"catrom", FilterCatrom, false},
		{"mitchell", FilterMitchell, false},
		{"hermite", FilterHermite, false},
		{"robidoux", FilterRobidoux, false},
		{"  lanczos  ", FilterLanczos, false},
		// Errors
		{"bilinear", "", true},
		{"", "", true},
		{"nearest", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseFilter(tt.input)
			if (err != nil) != tt.err {
				t.Errorf("ParseFilter(%q) error = %v, wantErr %v", tt.input, err, tt.err)
				return
			}
			if !tt.err && got != tt.want {
				t.Errorf("ParseFilter(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// --- AllFilters tests ---

func TestAllFilters(t *testing.T) {
	filters := AllFilters()
	if len(filters) == 0 {
		t.Error("AllFilters() returned empty")
	}

	seen := make(map[UpscaleFilter]bool)
	for _, f := range filters {
		if seen[f] {
			t.Errorf("duplicate filter: %s", f)
		}
		seen[f] = true
	}

	// Verify known filters exist
	for _, expected := range []UpscaleFilter{
		FilterLanczos, FilterCatrom, FilterMitchell,
		FilterHermite, FilterRobidoux,
	} {
		if !seen[expected] {
			t.Errorf("expected filter %s not in AllFilters()", expected)
		}
	}
}

// --- DefaultUpscaleConfig tests ---

func TestDefaultUpscaleConfig(t *testing.T) {
	config := DefaultUpscaleConfig("input.jpg", "output.png")

	if config.InputPath != "input.jpg" {
		t.Errorf("InputPath = %q, want %q", config.InputPath, "input.jpg")
	}
	if config.OutputPath != "output.png" {
		t.Errorf("OutputPath = %q, want %q", config.OutputPath, "output.png")
	}
	if config.Scale != 2.0 {
		t.Errorf("Scale = %v, want 2.0", config.Scale)
	}
	if config.Filter != FilterLanczos {
		t.Errorf("Filter = %q, want %q", config.Filter, FilterLanczos)
	}
	if config.Quality != 95 {
		t.Errorf("Quality = %d, want 95", config.Quality)
	}
	if config.Shrink {
		t.Error("Shrink = true, want false")
	}
}

// --- UpscaleResult.String() tests ---

func TestUpscaleResultString(t *testing.T) {
	result := UpscaleResult{
		InputPath:   "photo.jpg",
		OutputPath:  "photo_2x.jpg",
		InputWidth:  100,
		InputHeight: 200,
		OutWidth:    200,
		OutHeight:   400,
		Scale:       2.0,
		EngineName:  "imagemagick",
	}

	s := result.String()
	if s == "" {
		t.Error("String() returned empty")
	}
	// Should contain key information
	for _, expected := range []string{"photo.jpg", "photo_2x.jpg", "100x200", "200x400", "2.0x"} {
		if !containsStr(s, expected) {
			t.Errorf("String() = %q, missing %q", s, expected)
		}
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// --- buildUpscaleArgs snapshot test ---

func TestBuildUpscaleArgs(t *testing.T) {
	u := NewMagickUpscaler()
	config := UpscaleConfig{
		InputPath:  "test.jpg",
		OutputPath: "test_2x.jpg",
		Scale:      2.0,
		Filter:     FilterLanczos,
		Quality:    95,
		Shrink:     false,
	}

	args := u.buildUpscaleArgs(config)

	// Verify key arguments are present
	argsStr := joinArgs(args)

	// Must contain the filter
	if !containsStr(argsStr, "lanczos") {
		t.Errorf("args missing lanczos filter: %v", args)
	}
	// Must contain resize percentage
	if !containsStr(argsStr, "200%") {
		t.Errorf("args missing 200%% resize: %v", args)
	}
	// Must contain unsharp mask
	if !containsStr(argsStr, "0.5x0.5+0.8+0.02") {
		t.Errorf("args missing unsharp mask: %v", args)
	}
	// Must contain quality
	if !containsStr(argsStr, "95") {
		t.Errorf("args missing quality 95: %v", args)
	}
	// Must contain sampling factor
	if !containsStr(argsStr, "4:4:4") {
		t.Errorf("args missing 4:4:4 sampling: %v", args)
	}
	// Input and output paths
	if !containsStr(argsStr, "test.jpg") {
		t.Errorf("args missing input path: %v", args)
	}
	if !containsStr(argsStr, "test_2x.jpg") {
		t.Errorf("args missing output path: %v", args)
	}
}

func joinArgs(args []string) string {
	result := ""
	for _, a := range args {
		result += a + " "
	}
	return result
}
