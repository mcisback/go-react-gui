# SDL libraries

SDL 3.4.22, compressed with `gzip -9n`. An application contains only the file for its
own platform. SDL is under the zlib license, see [LICENSE-SDL.txt](LICENSE-SDL.txt).

| File | Origin |
| --- | --- |
| `windows_*.gz` | `SDL3.dll` from the official `SDL3-3.4.22-win32-x64.zip` and `-arm64.zip` |
| `darwin_*.gz` | the slices of the universal library in the official `SDL3-3.4.22.dmg`, with their original code signatures |
| `linux_*.gz` | built from the official `SDL3-3.4.22.tar.gz` as described below |

SHA-256 of the official downloads from <https://github.com/libsdl-org/SDL/releases/tag/release-3.4.22>:

```text
274a51d063f1e66dc4a529af80e52e5f9de382be3f045b84f0560d76b277f417  SDL3-3.4.22-win32-x64.zip
a3daabbd35969c97dc2c684024bf0e21eb1f8692eac59f7032d48607d8b9cb0b  SDL3-3.4.22-win32-arm64.zip
9f5e89a9280b25ed82fc74f647d56fc75e5aac10da3e79851db43c9725365231  SDL3-3.4.22.dmg
60311d7eb782ba4db8dcf29c01c25e04071973a464a31dd96016dcdbe3ec9427  SDL3-3.4.22.tar.gz
```

SHA-256 of the files here:

```text
abdf7dc61b2c585b0176472147c1483c2e03d1f22a39c25eb9bba124d4e6bc0c  darwin_amd64.gz
58b400e198a10159484b9c1970b028ea65222da8a782cfac21cac97e052bdbcd  darwin_arm64.gz
cbdd1eea6b0c154cd0d249bf7fd4fb48c158f966107d11d0817a175d45a680f3  linux_amd64.gz
70096478e300078b71c5e641f8411e32abb02cc94327246d31a74687b7e77222  linux_arm64.gz
adac693cca68264a2f4add720978bde08eefe2aeedb2a0d1e052f1a306f7c8e7  windows_amd64.gz
5a1fd41b77d8df46f739ac1d3ef22157b0c5c84e3cea0219c846c4bc9229bdc6  windows_arm64.gz
```

## Building the Linux libraries

There are no official ones. These were cross-compiled with zig 0.17.1 as the C compiler,
which allows choosing an old glibc: they need version 2.27 (2018) or later.

```sh
# CC runs: zig cc -target x86_64-linux-gnu.2.28 "$@"     (or aarch64-linux-gnu.2.28)
cmake -S SDL3-3.4.22 -B build -G Ninja -DCMAKE_TOOLCHAIN_FILE=toolchain.cmake \
  -DCMAKE_BUILD_TYPE=MinSizeRel -DSDL_TESTS=OFF -DSDL_STATIC=OFF -DSDL_INSTALL=OFF \
  -DSDL_AUDIO=OFF -DSDL_JOYSTICK=OFF -DSDL_HAPTIC=OFF -DSDL_HIDAPI=OFF -DSDL_SENSOR=OFF \
  -DSDL_CAMERA=OFF -DSDL_KMSDRM=OFF -DSDL_LIBUDEV=OFF \
  -DSDL_X11=ON -DSDL_WAYLAND=ON -DSDL_DEPS_SHARED=ON
ninja -C build
```

The development packages of X11, Wayland, xkbcommon, libdecor, D-Bus, IBus, EGL and OpenGL
are needed for their headers. SDL loads these libraries only when it uses them, so they
are not required on the user's system.

To update SDL, replace the files, the checksums and `Version` in `libsdl.go`, and run the
conformance suite.
