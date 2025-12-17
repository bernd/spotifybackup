spotifybackup
=============

spotifybackup is a fast and simple command line tool to backup your Spotify
saved tracks, saved albums, followed artists, and playlists. It saves all track information.

This application uses a built-in HTTPS OAuth flow to authenticate with Spotify
automatically through your system browser.

All information about your saved tracks, albums, followed artists, and playlists
will be saved to a file called `spotify_backup.json`. This file can be large due
to the amount of information stored.

### Instructions

1. Create a [Spotify app](https://developer.spotify.com/my-applications/#!/applications) and add `https://127.0.0.1:5000/callback` as a Redirect URI (note: must use HTTPS with the /callback path)
2. `export SPOTIFY_CLIENT_ID=... SPOTIFY_CLIENT_SECRET=...` (can save this in .bashrc/.zshrc)
3. `go get -v github.com/bernd/spotifybackup`
4. `go install github.com/bernd/spotifybackup`
5. run `spotifybackup` if `$GOPATH/bin` is in your path
6. run `spotifybackup info` to get information about the backup

### Configuration

#### OAuth Callback Port
The OAuth callback server port can be configured in two ways:

1. Command-line flag:
   ```bash
   spotifybackup --oauth-port 8080
   # or
   spotifybackup -p 8080
   ```

2. Environment variable:
   ```bash
   export SPOTIFY_OAUTH_PORT=8080
   spotifybackup
   ```

Default port is 5000. Remember to update your Spotify app's redirect URI if you change the port (e.g., `https://127.0.0.1:8080/callback`).

#### Custom TLS Certificate (Optional)
By default, spotifybackup automatically generates a self-signed TLS certificate for the OAuth callback server. Your browser will show a security warning - this is expected and safe to proceed.

If you prefer to use your own trusted certificate to avoid browser warnings, you can provide custom TLS certificate and key files:

1. Command-line flags:
   ```bash
   spotifybackup --tls-cert /path/to/cert.pem --tls-key /path/to/key.pem
   ```

2. Environment variables:
   ```bash
   export SPOTIFY_TLS_CERT=/path/to/cert.pem
   export SPOTIFY_TLS_KEY=/path/to/key.pem
   spotifybackup
   ```

**Note:** Both certificate and key files must be provided together. If you're using a custom certificate, make sure it's valid for 127.0.0.1 (or includes it as a Subject Alternative Name).

### Example
```bash
> spotifybackup backup
(progress printed here)
> spotifybackup info
Last backup: 2017-02-17T23:45:59+0000
Saved tracks: 1908
Saved albums: 245
Followed artists: 87
Playlists: 213 with 26188 tracks
Unique tracks across savedTracks and playlists: 23138
```

### Backup format (JSON)

- `backupTime` - ISO 8601 e.g. `2006-01-02T15:04:05-0700`
- `savedTracks` - array of [saved track objects](https://developer.spotify.com/web-api/object-model/#saved-track-object)
(with [full track objects](https://developer.spotify.com/web-api/object-model/#track-object-full))
- `savedAlbums` - array of [saved album objects](https://developer.spotify.com/documentation/web-api/reference/get-users-saved-albums)
(with full album information)
- `followedArtists` - array of [artist objects](https://developer.spotify.com/documentation/web-api/reference/get-followed)
(full artist information including genres, popularity, and follower counts)
- `playlists` - array of [simplified playlist objects](https://developer.spotify.com/web-api/object-model/#playlist-object-simplified)
containing the extra field `fetchedTracks` of [playlist track objects](https://developer.spotify.com/web-api/object-model/#playlist-track-object)
(with [full track objects](https://developer.spotify.com/web-api/object-model/#track-object-full))

### Todo

- Tests

Note: created this project as part of learning go
