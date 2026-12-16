# FFDEC Setup (JPEXS Free Flash Decompiler)

## Install location
`C:\Program Files (x86)\FFDec`

Files present: `ffdec` (sh), `ffdec.bat`, `ffdec.exe`, `ffdec-cli.exe`, `ffdec-cli.jar`, `ffdec.jar`, `ffdec.sh`, `soleditor.bat`, `translator.bat`, plus `flashlib/` and `lib/`.

## Version
`JPEXS Free Flash Decompiler v.26.6.0` (from `ffdec.bat -help`; install files dated 2026-11-27).

## Java
`C:\Program Files (x86)\Common Files\Oracle\Java\javapath\java.exe`
`java version "1.8.0_251"` (Java(TM) SE Runtime Environment build 1.8.0_251-b08, HotSpot 64-Bit VM build 25.251-b08).
Note: ffdec.bat runs `java -jar ffdec.jar`, so Java 8 on PATH is what FFDec uses.

## PATH change
- Machine PATH: untouched (never modified, does not contain FFDec).
- User PATH: already contained `C:\Program Files (x86)\FFDec` as its last entry, so **no permanent change was needed** (appended only-if-missing rule means zero writes and no duplicates).
- Session PATH: appended for the current shell with `$env:Path += ';C:\Program Files (x86)\FFDec'`.

Before the session change, `where.exe ffdec` already resolved (User PATH was live):
```
C:\Program Files (x86)\FFDec\ffdec
C:\Program Files (x86)\FFDec\ffdec.bat
C:\Program Files (x86)\FFDec\ffdec.exe
```

Verification in a NEW powershell process with PATH rebuilt from the registry (Machine + User):
```
MERGED_FFDEC_ENTRIES=C:\Program Files (x86)\FFDec
WHERE=C:\Program Files (x86)\FFDec\ffdec.bat
HELP=JPEXS Free Flash Decompiler v.26.6.0
```

## Working CLI invocations
```powershell
& 'C:\Program Files (x86)\FFDec\ffdec.bat' -help
& 'C:\Program Files (x86)\FFDec\ffdec.bat' -export script <outDir> <input.swf>
& 'C:\Program Files (x86)\FFDec\ffdec.bat' -export binaryData <outDir> <input.swf>
```
Notes:
- Quote the full path; the install dir contains spaces and parentheses. Calling `ffdec.bat` by bare name also works once FFDec is on PATH.
- Prefer `ffdec.bat`; `ffdec.exe` is the GUI launcher and would block on the desktop window.
- Export finishes with a final `OK` line and writes per-class `.as` files plus embedded binaryData blobs.
- The launcher defaults `FFDEC_MEMORY=1024m`; set `FFDEC_MEMORY` before calling for very large SWFs.

## Repository SWF note
In this repo, the game payload files named `6a41a5ba5c0006ab4e0c1321a2b05027` are NOT raw SWFs. The whole file is a CWS SWF XOR-obfuscated byte-by-byte with key `(index+1) % 3` (see `DisplayLoader.as` in `GameLoaders.swf`). XOR-decoding the file in place yields a valid `CWS`/`ZWS`/`FWS` SWF. `GameLoaders.swf` itself decodes that payload and calls `Loader.loadBytes` with `allowCodeImport=true`.

Decode recipe (PowerShell/Go/C#): for each byte at 0-based index `i`, `plain[i] = raw[i] XOR ((i+1) % 3)`; the result starts with `CWS` (compressed SWF, zlib body from offset 8).
