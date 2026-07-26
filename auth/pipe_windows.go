package auth

// Named pipe IPC is broken on Windows Go (net.Listen("pipe") returns "unknown network pipe").
// All pipe functions have been moved to protocol_windows.go using TCP sockets instead.
// This file is kept empty to avoid import issues.
