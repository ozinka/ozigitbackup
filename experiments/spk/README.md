# OziGitBackup DSM package probe

This unsigned diagnostic SPK tests DSM-1, the session and administrator checks of DSM-2, and the unprivileged process boundary of SAFE-4. It does not implement backups, notifications or external hostname login. It needs no optional DSM package, Git, Docker, Node, Python or Web Station at runtime.

The first target is a DSM 7.2.2-72806 Update 3 guest reporting DS920+. Confirm `uname -m` returns `x86_64` if unsure. The SPK declares DSM 7.2-64570 or later and the [x86_64 platform family](https://help.synology.com/developer-guide/appendix/platarchs.html). Guest compatibility has not been verified. This is a local manual-install experiment, not a signed release.

## Manual test

1. On the Mac, open the repository's dist directory. Verify the artifacts with `shasum -a 256 -c OziGitBackup-SHA256SUMS`. Use the freshly built files from this workspace.
2. Sign in to DSM directly as a local administrator. Use Package Center → Manual Install and select OziGitBackup-0.1.0-1-x86_64.spk. Confirm the publisher, package name and version. DSM may warn about third-party packages. Do not disable system safeguards. Start the package after installation.
3. Check Package Center for Running. Launch OziGitBackup from the DSM menu. Expect “Service running”, version 0.1.0-1, the last start in browser time and a positive start count. Record the count. The page uses the DSM origin. It has no separate port or password prompt.
4. Stop the package and start it again. The count should increase by one. Use “Check again” or reopen the page. A stopped package may lose its DSM menu link and route.
5. Install OziGitBackup-0.1.0-2-x86_64.spk over the running first build using Manual Install, without uninstalling. Reopen the page. The version must change and the count must advance from its previous value. The builds differ only in version.
6. If convenient during a planned reboot, confirm an enabled package starts automatically. Do not reboot a busy NAS solely for this check.
7. In a separate non-admin session, verify the icon is hidden. In a private signed-out window, request the DSM path `/webman/3rdparty/OziGitBackup/status.cgi`. DSM may block or redirect first. Neither user should receive service data. The static HTML itself contains no live data.
8. Remove the probe through Package Center when done. It never requests shared folder access. The only state is package-local diagnostics. The probe does not test uninstall survival of actual backups.

## Troubleshooting

If installation fails, capture the exact Package Center error, DSM build and guest architecture. If the menu is missing, sign back in and check the package state. A 403 indicates that DSM session or local group validation failed. A 503 indicates unavailable service state. If the static page loads but the CGI fails, check the HTTP status only. Do not share cookies, headers, tokens or serial numbers.

Optional read-only SSH checks for an authorized local administrator:

```sh
uname -m
/usr/syno/bin/synopkg status OziGitBackup
ls -l /var/packages/OziGitBackup/var/
cat /var/packages/OziGitBackup/var/status.json
tail -n 20 /var/packages/OziGitBackup/var/service.log
```

An empty service.log is expected during normal operation. If access is denied, use Package Center diagnostics. Do not grant the service extra permissions to work around a failed test.

## Build and verification

Run as a non-root user from this directory. Use Go 1.22 or newer and Python 3.10+ for building. Node 20+ is only used for the optional JavaScript test. There are no external modules.

```sh
go vet ./...
go test -race -count=1 ./...
node --test status.test.cjs
python3 build.py
cd ../../dist
shasum -a 256 -c OziGitBackup-SHA256SUMS
```

The builder uses a static Go Linux/amd64 v1 executable, standard USTAR and gzip, [package files](https://help.synology.com/developer-guide/synology_package/introduction.html), [package privileges](https://help.synology.com/developer-guide/privilege/privilege_config.html), and [desktop configuration](https://help.synology.com/developer-guide/integrate_dsm/config.html). The INFO payload checksum is for DSM compatibility. SHA-256 covers each complete SPK. Checksums do not authenticate the publisher.

The package user holds an exclusive service lock. A stale lock file alone does not count as running. The controller waits for startup and stops the worker through a local marker. The daemon refuses root. The static page calls a read-only CGI which uses [DSM authentication](https://help.synology.com/developer-guide/integrate_dsm/web_authentication.html) and numeric membership of the local administrators group. It fails closed. No identity data is written to the status JSON. The handler reads the lock, not a TCP endpoint. A running lock proves process presence only.

The local lifecycle test uses host binaries, temporary package directories, the real start-stop-status script and stubbed identity commands. The builder checks metadata, shell syntax, icons, executable modes and the static ELF target. Neither substitutes for Package Center, DSM CGI permissions, boot or actual NAS upgrade tests.
