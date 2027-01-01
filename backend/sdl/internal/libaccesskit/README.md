# AccessKit libraries

[AccessKit](https://github.com/AccessKit/accesskit-c) 0.24.0 connects screen readers, compressed with `gzip -9n`. An application contains only the file for its own platform. It is under the MIT license; parts come from Chromium. See [LICENSE-MIT.txt](LICENSE-MIT.txt) and [LICENSE-chromium.txt](LICENSE-chromium.txt).

| File | Origin |
| --- | --- |
| `darwin_*.gz` | `libaccesskit.dylib` from the official `accesskit-c-0.24.0.zip` |
| `linux_*.gz`, `windows_*.gz` | built from the official source as described below |

The official library for Linux needs glibc 2.39 (2024), is 23 MB in size and does not exist for arm64. The one for Windows needs the Visual C++ runtime, which not every computer has.

SHA-256 of the official downloads from <https://github.com/AccessKit/accesskit-c/releases/tag/0.24.0>:

```text
648da01c966ad94aef91d15b3af3ffb1f988c137368608b441e3ca4e949cc186  accesskit-c-0.24.0.zip
1baceb14b3f99f06f6212e8138d96af1f5e1c1a0baf862cb074a76efcc8c03c8  0.24.0.tar.gz (source)
```

SHA-256 of the files here:

```text
298ab3d65fa3ad50108971d2cc648179d9bbcc1e0f6716a591453c1fa1b9b460  darwin_amd64.gz
d74fe4e03783fa25e74a1a541cd26fb50813e95f4a243601d200ea59ebc6a11c  darwin_arm64.gz
869423e84cbd8acbb08569ac063b5b05cf377d79ce226b65270f6bf26f761a3b  linux_amd64.gz
a8a5c3f200f7da20ccc4401d34e112cd1206b5a8c2d4d96119df77b74688dacd  linux_arm64.gz
cad304f27e4590ebbf317885f1cba7c8cb570f3315954e8a90703d591ba37ff9  windows_amd64.gz
8a5c6c0f9645ebfca18c81032853af2c61dd6e79c8cc1ab83e7a9eaea467a204  windows_arm64.gz
```

## Building the libraries

With Rust 1.101, zig 0.17.1 and [cargo-zigbuild](https://github.com/rust-cross/cargo-zigbuild), in the folder of the source:

```sh
export CARGO_PROFILE_RELEASE_STRIP=symbols CARGO_PROFILE_RELEASE_DEBUG=false
for cpu in x86_64 aarch64; do
  cargo zigbuild --locked --release --target $cpu-unknown-linux-gnu.2.28
  cargo zigbuild --locked --release --target $cpu-pc-windows-gnullvm
done
```

To update AccessKit, replace the files, the checksums and `Version` in `libaccesskit.go`. Compare the numbers and structs in `accesskit.go` and `reader.go` with the new header, since they can change. Then run `internal/readertest/check.sh`.
