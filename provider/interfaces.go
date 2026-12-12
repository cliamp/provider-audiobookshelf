package provider

import (
	"context"
	"time"

	"github.com/cliamp/provider-audiobookshelf/playlist"
)

// Searcher is implemented by providers that support searching for tracks.
type Searcher interface {
	SearchTracks(ctx context.Context, query string, limit int) ([]playlist.Track, error)
}

// ArtistBrowser is implemented by providers that support listing artists
// and their albums.
type ArtistBrowser interface {
	Artists() ([]ArtistInfo, error)
	ArtistAlbums(artistID string) ([]AlbumInfo, error)
}

// AlbumBrowser is implemented by providers that support paginated album
// listing with configurable sort order.
type AlbumBrowser interface {
	AlbumList(sortType string, offset, size int) ([]AlbumInfo, error)
	AlbumSortTypes() []SortType
	DefaultAlbumSort() string
}

// AlbumTrackLoader is implemented by providers that can return the tracks
// of a specific album (as opposed to a playlist).
type AlbumTrackLoader interface {
	AlbumTracks(albumID string) ([]playlist.Track, error)
}

// PlaybackReporter is implemented by providers that accept now-playing and
// playback-completion reports for tracks they originated.
type PlaybackReporter interface {
	CanReportPlayback(track playlist.Track) bool
	// ReportNowPlaying and ReportScrobble return the failure so the caller can
	// record it; reporting is best-effort and never blocks playback.
	ReportNowPlaying(track playlist.Track, position time.Duration, canSeek bool) error
	ReportScrobble(track playlist.Track, elapsed, duration time.Duration, canSeek bool) error
}

// ProgressReporter is implemented by providers that track listening position
// server-side and accept interim updates while a track plays, not only at its
// start and end.
type ProgressReporter interface {
	PlaybackReporter
	// ReportProgress sends an interim position update for a playing track.
	ReportProgress(track playlist.Track, position time.Duration) error
}

// TrackPosition is implemented by providers that can report where a single
// track should resume from.
type TrackPosition interface {
	// CanTrackPosition reports whether track belongs to this provider.
	CanTrackPosition(track playlist.Track) bool
	// TrackPosition returns the saved position for track, or 0 to start over.
	TrackPosition(track playlist.Track) time.Duration
}

// ResumeTarget is implemented by providers that track listening position
// server-side and can point the UI at where to continue.
type ResumeTarget interface {
	// ResumeTarget returns the index within tracks to continue from and the
	// offset into that track. It returns (0, 0) when there is no stored
	// position.
	ResumeTarget(playlistID string, tracks []playlist.Track) (index int, offset time.Duration)
}

// BrowseLabeler is implemented by providers whose catalog is not music, so the
// browse overlay can use the right vocabulary.
type BrowseLabeler interface {
	// BrowseLabels returns the singular nouns for the artist and album levels,
	// e.g. ("Author", "Book").
	BrowseLabels() (artist, album string)
}

// Closer is implemented by providers that hold resources (sessions,
// connections) that should be released on shutdown.
type Closer interface {
	Close()
}
