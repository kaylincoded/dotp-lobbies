package characters

// The Linux app ships the Windows reader and runs it in the game's Proton
// prefix: Wine authorizes its wineserver to read every process in a prefix,
// so ReadProcessMemory works there without root or a ptrace exception.
//go:generate env GOOS=windows GOARCH=amd64 go build -trimpath -ldflags=-s -o embedded/dotp-characters.exe ../cmd/dotp-characters
