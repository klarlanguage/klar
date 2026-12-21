package format

type FileType int

const (
	KlarFile FileType = iota
	KlonFile
	GlasLockFile
)
