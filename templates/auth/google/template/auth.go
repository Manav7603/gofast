package main

import "os"

func init() {
	_ = os.Getenv("GOOGLE_CLIENT_ID")
	_ = os.Getenv("GOOGLE_CLIENT_SECRET")
}
