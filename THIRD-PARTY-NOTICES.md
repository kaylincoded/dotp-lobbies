# Third-party notices

Dawson Oaks Lobbies includes or is built from the following. Go and npm
dependencies keep their own licenses, listed in their packages.

## Laravel for Go application skeleton

The project started from the Laravel for Go starter (github.com/laravel/go).

    The MIT License (MIT)
    
    Copyright (c) Laravel Holdings Inc.
    
    Permission is hereby granted, free of charge, to any person obtaining a copy
    of this software and associated documentation files (the "Software"), to deal
    in the Software without restriction, including without limitation the rights
    to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
    copies of the Software, and to permit persons to whom the Software is
    furnished to do so, subject to the following conditions:
    
    The above copyright notice and this permission notice shall be included in
    all copies or substantial portions of the Software.
    
    THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
    IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
    FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
    AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
    LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
    OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
    THE SOFTWARE.
    

## Steamworks API (libsteam_api.so)

The Linux build embeds `steam/libsteam_api.so` (amd64) or
`steam/libsteam_api_arm64.so` (arm64), the Steamworks API redistributable by Valve Corporation, under the Steamworks SDK terms. The
Windows build ships nothing of Valve's: it loads the `steam_api64.dll` from
the user's own install of Dawson Oaks Trailer Park.

## Fonts

Anton, Lilita One and Barlow are bundled through Fontsource and licensed under
the SIL Open Font License 1.1. Impact is used when it is installed on the
user's system and is not distributed with the app.
