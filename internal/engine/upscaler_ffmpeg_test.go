package engine

import (
	"testing"
)

// --- ParseResolution tests ---

func TestParseResolution(t *testing.T) {
	tests := []struct {
		input string
		want  Resolution
		err   bool
	}{
		{"720p", Res720p, false},
		{"1080p", Res1080p, false},
		{"1440p", Res1440p, false},
		{"2k", Res2K, false},
		{"4k", Res4K, false},
		{"  4K  ", Res4K, false},
		// Errors
		{"8k", "", true},
		{"", "", true},
		{"1080", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseResolution(tt.input)
			if (err != nil) != tt.err {
				t.Errorf("ParseResolution(%q) error = %v, wantErr %v", tt.input, err, tt.err)
				return
			}
			if !tt.err && got != tt.want {
				t.Errorf("ParseResolution(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// --- AllResolutions tests ---

func TestAllResolutions(t *testing.T) {
	resolutions := AllResolutions()
	if len(resolutions) == 0 {
		t.Error("AllResolutions() returned empty")
	}

	seen := make(map[Resolution]bool)
	for _, r := range resolutions {
		if seen[r] {
			t.Errorf("duplicate resolution: %s", r)
		}
		seen[r] = true
	}

	for _, expected := range []Resolution{Res720p, Res1080p, Res1440p, Res2K, Res4K} {
		if !seen[expected] {
			t.Errorf("expected resolution %s not in AllResolutions()", expected)
		}
	}
}

// --- GetTargetDimensions tests ---

func TestGetTargetDimensions(t *testing.T) {
	tests := []struct {
		name   string
		res    Resolution
		inW    int
		inH    int
		wantW  int
		wantH  int
	}{
		{
			name: "1080p to 4k landscape",
			res:  Res4K, inW: 1920, inH: 1080,
			wantW: 3840, wantH: 2160,
		},
		{
			name: "720p to 1080p landscape",
			res:  Res1080p, inW: 1280, inH: 720,
			wantW: 1920, wantH: 1080,
		},
		{
			name: "480p to 4k landscape",
			res:  Res4K, inW: 854, inH: 480,
			wantW: 3840, wantH: 2158,
		},
		{
			name: "1080p portrait to 4k (preserves aspect ratio)",
			res:  Res4K, inW: 1080, inH: 1920,
			wantW: 1216, wantH: 2160,
		},
		{
			name: "720p square to 4k",
			res:  Res4K, inW: 720, inH: 720,
			wantW: 2160, wantH: 2160,
		},
		{
			name: "1080p to 1080p (stays same)",
			res:  Res1080p, inW: 1920, inH: 1080,
			wantW: 1920, wantH: 1080,
		},
		{
			name: "4k to 1080p (downscale)",
			res:  Res1080p, inW: 3840, inH: 2160,
			wantW: 1920, wantH: 1080,
		},
		{
			name: "ultrawide 21:9 to 4k",
			res:  Res4K, inW: 2560, inH: 1080,
			wantW: 3840, wantH: 1620,
		},
		{
			name: "invalid input dimensions (fallback)",
			res:  Res4K, inW: 0, inH: 0,
			wantW: 3840, wantH: 2160,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotW, gotH := GetTargetDimensions(tt.res, tt.inW, tt.inH)
			if gotW != tt.wantW || gotH != tt.wantH {
				t.Errorf("GetTargetDimensions(%s, %d, %d) = (%d, %d), want (%d, %d)",
					tt.res, tt.inW, tt.inH, gotW, gotH, tt.wantW, tt.wantH)
			}
			// Verify even dimensions (required by most codecs)
			if gotW%2 != 0 {
				t.Errorf("output width %d is not even", gotW)
			}
			if gotH%2 != 0 {
				t.Errorf("output height %d is not even", gotH)
			}
		})
	}
}

// --- ParseVideoCodec tests ---

func TestParseVideoCodec(t *testing.T) {
	tests := []struct {
		input string
		want  VideoCodec
		err   bool
	}{
		{"h264", CodecH264, false},
		{"h265", CodecH265, false},
		{"H264", CodecH264, false},
		{"H265", CodecH265, false},
		// Errors
		{"vp9", "", true},
		{"av1", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseVideoCodec(tt.input)
			if (err != nil) != tt.err {
				t.Errorf("ParseVideoCodec(%q) error = %v, wantErr %v", tt.input, err, tt.err)
				return
			}
			if !tt.err && got != tt.want {
				t.Errorf("ParseVideoCodec(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// --- parseVideoDimensions tests ---

func TestParseVideoDimensions(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wantW  int
		wantH  int
		wantErr bool
	}{
		{
			name: "h264 1080p",
			input: `  Duration: 00:01:30.00, start: 0.000000, bitrate: 5000 kb/s
    Stream #0:0(und): Video: h264 (High), yuv420p(progressive), 1920x1080 [SAR 1:1 DAR 16:9]`,
			wantW: 1920, wantH: 1080,
		},
		{
			name: "hevc 4k",
			input: `  Duration: 00:02:00.00, start: 0.000000, bitrate: 10000 kb/s
    Stream #0:0(und): Video: hevc (Main), yuv420p(tv), 3840x2160 [SAR 1:1 DAR 16:9]`,
			wantW: 3840, wantH: 2160,
		},
		{
			name: "vp9 720p",
			input: `  Duration: 00:00:30.00, start: 0.000000, bitrate: 2000 kb/s
    Stream #0:0: Video: vp9, yuv420p, 1280x720`,
			wantW: 1280, wantH: 720,
		},
		{
			name: "no video stream",
			input: `  Duration: 00:00:30.00, start: 0.000000, bitrate: 128 kb/s
    Stream #0:0: Audio: aac, 44100 Hz, stereo`,
			wantErr: true,
		},
		{
			name:    "empty output",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotW, gotH, err := parseVideoDimensions(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseVideoDimensions() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && (gotW != tt.wantW || gotH != tt.wantH) {
				t.Errorf("parseVideoDimensions() = (%d, %d), want (%d, %d)", gotW, gotH, tt.wantW, tt.wantH)
			}
		})
	}
}

// --- GetVideoDuration tests ---

func TestGetVideoDuration(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{
			input: "Duration: 00:01:30.00, start: 0.000000, bitrate: 5000 kb/s",
			want:  90.0,
		},
		{
			input: "Duration: 02:15:45.50, start: 0.000000, bitrate: 10000 kb/s",
			want:  8145.5,
		},
		{
			input: "Duration: 00:00:05.25",
			want:  5.25,
		},
		{
			input: "no duration here",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := GetVideoDuration(tt.input)
			if got != tt.want {
				t.Errorf("GetVideoDuration(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- buildUpscaleArgs snapshot tests ---

func TestBuildUpscaleArgs_H264(t *testing.T) {
	u := NewFFmpegUpscaler()
	config := UpscaleConfig{
		InputPath:       "video.mp4",
		OutputPath:      "video_4k.mp4",
		Scale:           2.0,
		VideoCodec:      CodecH264,
		CRF:             18,
		EncodingPreset:  "medium",
		CopyAudio:       true,
	}

	args := u.buildUpscaleArgs(config, 3840, 2160)
	argsStr := joinArgs(args)

	// Must contain the input
	if !containsStr(argsStr, "video.mp4") {
		t.Errorf("args missing input path: %v", args)
	}
	// Must contain the output
	if !containsStr(argsStr, "video_4k.mp4") {
		t.Errorf("args missing output path: %v", args)
	}
	// Must contain lanczos scale filter with target dimensions
	if !containsStr(argsStr, "scale=3840:2160:flags=lanczos") {
		t.Errorf("args missing lanczos scale filter: %v", args)
	}
	// Must contain h264 codec
	if !containsStr(argsStr, "libx264") {
		t.Errorf("args missing libx264 codec: %v", args)
	}
	// Must contain CRF 18
	if !containsStr(argsStr, "18") {
		t.Errorf("args missing crf 18: %v", args)
	}
	// Must contain audio copy
	if !containsStr(argsStr, "copy") {
		t.Errorf("args missing audio copy: %v", args)
	}
	// Must contain pixel format
	if !containsStr(argsStr, "yuv420p") {
		t.Errorf("args missing pixel format: %v", args)
	}
}

func TestBuildUpscaleArgs_H265(t *testing.T) {
	u := NewFFmpegUpscaler()
	config := UpscaleConfig{
		InputPath:       "clip.mp4",
		OutputPath:      "clip_4k.mp4",
		Scale:           2.0,
		VideoCodec:      CodecH265,
		CRF:             20,
		EncodingPreset:  "slow",
		CopyAudio:       false,
	}

	args := u.buildUpscaleArgs(config, 3840, 2160)
	argsStr := joinArgs(args)

	// Must contain h265 codec
	if !containsStr(argsStr, "libx265") {
		t.Errorf("args missing libx265 codec: %v", args)
	}
	// Must contain preset slow
	if !containsStr(argsStr, "slow") {
		t.Errorf("args missing preset slow: %v", args)
	}
	// Must contain audio re-encode (aac)
	if !containsStr(argsStr, "aac") {
		t.Errorf("args missing aac audio codec: %v", args)
	}
}

func TestBuildUpscaleArgs_Defaults(t *testing.T) {
	u := NewFFmpegUpscaler()
	config := UpscaleConfig{
		InputPath:  "input.mp4",
		OutputPath: "output.mp4",
		CopyAudio:  true,
	}

	args := u.buildUpscaleArgs(config, 1920, 1080)
	argsStr := joinArgs(args)

	// Should default to h264
	if !containsStr(argsStr, "libx264") {
		t.Errorf("args should default to libx264: %v", args)
	}
	// Should default to crf 18
	if !containsStr(argsStr, "18") {
		t.Errorf("args should default to crf 18: %v", args)
	}
	// Should default to medium preset
	if !containsStr(argsStr, "medium") {
		t.Errorf("args should default to medium preset: %v", args)
	}
	// Should default to audio copy
	if !containsStr(argsStr, "copy") {
		t.Errorf("args should default to audio copy: %v", args)
	}
}

// --- Resolution String tests ---

func TestResolutionString(t *testing.T) {
	tests := []struct {
		res  Resolution
		want string
	}{
		{Res720p, "720p"},
		{Res1080p, "1080p"},
		{Res4K, "4k"},
	}

	for _, tt := range tests {
		if got := tt.res.String(); got != tt.want {
			t.Errorf("Resolution(%s).String() = %q, want %q", tt.res, got, tt.want)
		}
	}
}
