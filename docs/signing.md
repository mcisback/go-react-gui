# Signing your application

Windows and macOS warn people about applications from the internet whose author they do not know. A signature says who made the application, and that nobody has changed it since. This page shows how to sign what `greg package` makes. greg does not sign anything
itself, because that needs your personal keys.

- [Do you need it?](#do-you-need-it)
- [macOS](#macos)
- [Windows](#windows)
- [Linux](#linux)
- [On a server](#on-a-server)
- [If something does not work](#if-something-does-not-work)

Rules and prices change from time to time. Those for Windows are from a page of Microsoft of April 2026. Look at the linked pages before you pay for something.

## Do you need it?

| You give the application to | |
| --- | --- |
| yourself, friends, a few testers | No. They can open it [in spite of the warning](tutorials/12-publishing.md#step-5-try-them) |
| colleagues with computers that a company manages | Ask the administrator. They can often allow it without a signature that costs money |
| everybody, on macOS | Yes. Without it, most people will not manage to open it. It costs 99 US dollars a year |
| everybody, on Windows | It helps, but the warning does not disappear at once. See [below](#windows) |
| everybody, on Linux | No. There is no such check |

**Sign last.** Every change after signing makes the signature invalid. So the order is: `greg package`, sign, then make the archive.

## macOS

Two things are necessary: a **signature** with your certificate, and the **notarization**, for which Apple checks the application for malware. It usually takes some minutes.

### 1. Prepare once

1. Join the [Apple Developer Program](https://developer.apple.com/programs/).
2. Create a certificate of the kind **Developer ID Application**: in Xcode below *Settings → Accounts → Manage Certificates*, or on the [web site](https://developer.apple.com/account/resources/certificates). Others, such as *Apple Development*, do not
   work for this. Keep a copy in a safe place.
3. Create an app-specific password for your Apple account at [account.apple.com](https://account.apple.com), and save it on your Mac under a name. Your team ID is on the membership page:

```sh
xcrun notarytool store-credentials "my-notary" --apple-id "you@example.com" --team-id "ABCDE12345"
```

4. Save this file as `entitlements.plist` in your project:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>com.apple.security.cs.disable-library-validation</key>
	<true/>
</dict>
</plist>
```

**This file is important.** Your application contains the graphics library SDL, which does not have your signature. Without this permission, macOS does not let a notarized application load it, and no window opens.

### 2. Sign and notarize each version

```sh
greg package -target macos
cd dist/macos

codesign --force --options runtime --timestamp --entitlements ../../entitlements.plist \
	--sign "Developer ID Application: Your Name (ABCDE12345)" Postcard.app

ditto -c -k --keepParent Postcard.app Postcard.zip
xcrun notarytool submit Postcard.zip --keychain-profile "my-notary" --wait

xcrun stapler staple Postcard.app
rm Postcard.zip
ditto -c -k --keepParent Postcard.app Postcard.zip
```

`security find-identity -v -p codesigning` shows the exact name of your certificate. The last three lines attach the result to the application, so that it also opens without the internet. A `.zip` cannot hold it, so the archive is made again.

### 3. Check it

```sh
codesign --verify --deep --strict --verbose=2 Postcard.app
spctl --assess --type execute --verbose Postcard.app    # should say: source=Notarized Developer ID
```

Then download the archive with a browser, best on another Mac, and **open the application**. Only that shows that the window appears, too.

### Without a Mac

[`rcodesign`](https://gregoryszorc.com/docs/apple-codesign/stable/) does all of it on Linux and Windows. Export the certificate with its key as a `.p12` file, and create a key for the App Store Connect API as its manual explains:

```sh
rcodesign sign --p12-file developer-id.p12 --p12-password-file password.txt \
	--code-signature-flags runtime --entitlements-xml-file entitlements.plist Postcard.app
rcodesign notary-submit --api-key-file key.json --staple Postcard.app
```

Its authors recommend notarizing the first version with the tools of Apple on a Mac, since mistakes are easier to find there.

## Windows

If a program from the internet is new, Windows SmartScreen shows "Windows protected your PC". A signature alone does not prevent that: **the warning disappears when enough people have downloaded the program.** With a signature, Windows shows your name instead of "Unknown publisher", and companies are
less likely to block it.

| | Price, approximately | For whom |
| --- | --- | --- |
| [Microsoft Store](https://learn.microsoft.com/windows/apps/publish/) with an MSIX package | free | everybody. No warning at all, because Microsoft signs it. greg does not make MSIX packages |
| [Azure Artifact Signing](https://learn.microsoft.com/azure/trusted-signing/), called Trusted Signing before | 10 US dollars a month | organizations in the USA, Canada, the EU and the United Kingdom; single persons only in the USA and Canada |
| OV certificate, for example from DigiCert, Sectigo or GlobalSign | 150 to 300 US dollars a year | everybody. The key is on a USB stick or with a service |
| EV certificate | from 400 US dollars a year | not worth it for this purpose: since 2024, it does not avoid the warning anymore |
| [SignPath Foundation](https://signpath.org) | free | open source projects that it accepts |

Microsoft [compares them in detail](https://learn.microsoft.com/windows/apps/package-and-deploy/code-signing-options).

### With a certificate

`signtool` is part of the [Windows SDK](https://developer.microsoft.com/windows/downloads/windows-sdk/). With the USB stick connected:

```sh
signtool sign /a /fd SHA256 /tr http://timestamp.digicert.com /td SHA256 /d "Postcard" Postcard.exe
signtool verify /pa /v Postcard.exe
```

| | |
| --- | --- |
| `/a` | chooses the best certificate. If you have several, name one with `/n "Your Name"` |
| `/fd SHA256` | the kind of checksum |
| `/tr`, `/td` | adds the time. **Do not leave it out**: without it, the signature ends together with your certificate, also for programs that people have already |
| `/pa` | checks by the rules for programs. Without it, `verify` applies those for drivers, and fails |

If you have an [installer](packaging.md#installers), sign the program first, make the installer with `-keep`, and sign that, too.

### With Azure Artifact Signing

It works with `signtool` and an extension, and with an action for GitHub. Microsoft explains [how to set it up](https://learn.microsoft.com/azure/trusted-signing/how-to-signing-integrations).

### Without Windows

[Jsign](https://ebourg.github.io/jsign/) signs on Linux and macOS, with USB sticks, Azure and other services. With a certificate in files, such as one for testing, [osslsigncode](https://github.com/mtrojnar/osslsigncode) works as well:

```sh
osslsigncode sign -certs certificate.pem -key key.pem -h sha256 -n "Postcard" \
	-ts http://timestamp.digicert.com -in Postcard.exe -out Postcard-signed.exe
```

## Linux

Nothing checks programs when they are opened. So that people can find out whether a download is complete and comes from you, publish checksums, and sign these:

```sh
sha256sum Postcard-linux.tar.gz > checksums.txt
gpg --armor --detach-sign checksums.txt
```

## On a server

A workflow for GitHub can sign as well, between `greg package` and the archives. For macOS, that part needs `runs-on: macos-latest`, or `rcodesign`.

- **Never put keys or passwords into the repository.** Use *Settings → Secrets and variables → Actions*.
- Let only releases use them, not every pull request. An *environment* with a required approval helps.
- If a key gets into the wrong hands, have the certificate revoked at once.

## If something does not work

**macOS: no window appears, and the terminal says `library load disallowed` or `code signature … not valid for use in process`.** The entitlement is missing. `codesign -d --entitlements - Postcard.app` has to show `disable-library-validation`.

**macOS: `The executable does not have the hardened runtime enabled`.** `--options runtime` is missing.

**macOS: the notarization ends with `Invalid`.** The log says why: `xcrun notarytool log <id> --keychain-profile "my-notary"`, with the ID that `submit` has shown.

**macOS: `stapler` reports error 65.** Often the application was changed or signed again after it was submitted. Sign, submit and staple the same one.

**Windows: the warning still appears.** That is normal for a new version with few downloads. Nothing is wrong if the name of the publisher is right.

**Windows: a virus scanner reports the program.** That happens to new Go programs, also without a reason. Send it to the maker of the scanner as a false alarm; [Microsoft has a form](https://www.microsoft.com/wdsi/filesubmission).

---

We have signed packages of greg for macOS and Windows with certificates for testing, and checked the signatures. We have not notarized one yet, because that needs a paid account. If you do, please [tell us](https://github.com/mcisback/go-react-gui/issues) whether everything here is right.
