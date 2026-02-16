package aria2

// DownloadStatus represents the status of a download
type DownloadStatus struct {
	GID              string  `json:"gid"`
	Status           string  `json:"status"`
	TotalLength      int64   `json:"totalLength"`
	CompletedLength  int64   `json:"completedLength"`
	DownloadSpeed    int64   `json:"downloadSpeed"`
	UploadSpeed      int64   `json:"uploadSpeed"`
	ErrorCode        int     `json:"errorCode"`
	ErrorMessage     string  `json:"errorMessage"`
	Files            []File  `json:"files"`
}

// File represents a file in a download
type File struct {
	Path       string `json:"path"`
	Length     int64  `json:"length"`
	Completed  bool   `json:"completed"`
	Selected   bool   `json:"selected"`
	URIs       []URI  `json:"uris"`
}

// URI represents a URI in a download
type URI struct {
	URI string `json:"uri"`
	Status string `json:"status"`
}

// GlobalStat represents global statistics
type GlobalStat struct {
	NumActive     string `json:"numActive"`
	NumWaiting    string `json:"numWaiting"`
	NumStopped    string `json:"numStopped"`
	DownloadSpeed string `json:"downloadSpeed"`
	UploadSpeed   string `json:"uploadSpeed"`
}

// Version represents aria2 version info
type Version struct {
	Version        string   `json:"version"`
	EnabledFeatures []string `json:"enabledFeatures"`
}
