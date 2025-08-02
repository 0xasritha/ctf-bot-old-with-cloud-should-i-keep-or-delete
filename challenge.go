package main

// should have a CloudUploader instead of CTFBot having a CloudUploader, then each CloudUploader should have an Upload() function, then in CTFBot should loop through it's challenges and for each one call CloudUploader.Upload()
type Challenge struct {
	// TODO: need all these?
	name     string
	path     string
	category string
}
