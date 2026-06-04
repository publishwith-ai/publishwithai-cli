package clipub

// allowedExt is a client-side pre-filter for the file types the server accepts.
//
// Source of truth is the mcpub server's internal/content.allowedMIME map; this
// CLI is a separate module and cannot import it, so the set is mirrored here.
// The server remains the authoritative enforcer — anything that slips through is
// rejected there and surfaced as an APIError. Keep this list in sync on changes.
var allowedExt = map[string]bool{
	".html":  true,
	".htm":   true,
	".css":   true,
	".js":    true,
	".json":  true,
	".png":   true,
	".jpg":   true,
	".jpeg":  true,
	".gif":   true,
	".svg":   true,
	".ico":   true,
	".webp":  true,
	".woff":  true,
	".woff2": true,
	".ttf":   true,
	".eot":   true,
	".txt":   true,
	".xml":   true,
	".md":    true,
}
