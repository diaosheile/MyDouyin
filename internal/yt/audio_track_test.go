package yt

import "testing"

func TestPickFormatsPrefersOriginalOverHigherBitrateHindiDub(t *testing.T) {
	formats := []Format{
		{
			Itag: 137, MimeType: `video/mp4; codecs="avc1.640028"`, Codecs: "avc1.640028",
			Width: 1920, Height: 1080, FPS: 30, Bitrate: 2_500_000, IsVideo: true,
		},
		// Higher bitrate Hindi AI auto-dub track (would previously win purely on bitrate).
		{
			Itag: 140, MimeType: `audio/mp4; codecs="mp4a.40.2"`, Codecs: "mp4a.40.2",
			Bitrate: 131_200, AudioChannels: 2, IsAudio: true,
			AudioTrackID: "hi.3", AudioTrackName: "Hindi", AudioIsAutoDubbed: true, Xtags: "acont=dubbed-auto:lang=hi",
		},
		// Slightly lower bitrate English original track.
		{
			Itag: 140, MimeType: `audio/mp4; codecs="mp4a.40.2"`, Codecs: "mp4a.40.2",
			Bitrate: 129_800, AudioChannels: 2, IsAudio: true,
			AudioTrackID: "en.4", AudioTrackName: "English original", AudioIsDefault: true, AudioIsOriginal: true,
			Xtags: "acont=original:lang=en",
		},
		// Higher bitrate descriptive audio track.
		{
			Itag: 140, MimeType: `audio/mp4; codecs="mp4a.40.2"`, Codecs: "mp4a.40.2",
			Bitrate: 132_000, AudioChannels: 2, IsAudio: true,
			AudioTrackID: "en.2", AudioTrackName: "English descriptive", Xtags: "acont=descriptive:lang=en",
		},
	}

	_, audio := PickFormats(formats, 1080, true, false)
	if audio == nil {
		t.Fatal("PickFormats returned nil audio")
	}
	if audio.AudioTrackID != "en.4" {
		t.Fatalf("PickFormats picked audio track %q (%q), want original en.4", audio.AudioTrackID, audio.AudioTrackName)
	}
}
