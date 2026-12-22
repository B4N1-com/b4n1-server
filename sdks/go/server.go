// Package server is the Go SDK for b4n1-server: an HTTP client for an
// application served by the jewel, plus control of that application's process.
//
// b4n1-server is a link-time library and ships no binary of its own, so what
// this package talks to is the application the caller built with it. Standard
// library only: the wrapper adds no dependency to the caller's module.
package server

// Version is the SDK version. `sdk bump` rewrites it with the crate version.
const Version = "0.1.1"

// UserAgent identifies this wrapper on every request it sends.
const UserAgent = "b4n1-server-go/" + Version
