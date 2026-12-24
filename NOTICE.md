# Notice

QUANTIXA is a modified version of [ARTEX](https://github.com/BaaRai/ARTEX), copyright of the
ARTEX authors and contributors. It is based on upstream commit `b750e3f`.

Both are licensed under the GNU Affero General Public License v3.0 (see [LICENSE](LICENSE)).
The complete source code of this version is at <https://github.com/psudobeast/artex>.

## Changes in this version

- 2026-12-24: product name, logo, user interface text, agent messages, reports and documentation
  renamed from ARTEX to QUANTIXA. The built-in login account is renamed the same way.
- 2026-12-24: added the QUANTIXA Android app (`mobile/android`) and the user manual
  (`docs/USER_MANUAL.md`).
- 2026-12-24: added the QUANTIXA app for Windows (`desktop/windows`). The setup page takes the setup
  token from the address the app opens.
- 2026-12-24: `docker-compose.desktop.yml` keeps the files of sandboxed commands in the same volume as
  the server, so both see them.

## Names that keep `artex`

The Go module path, binary, container image and service names, `ARTEX_*` environment variables,
`X-ARTEX-*` headers, the firewall chain names and the database name are unchanged. They are
identifiers, and existing installations, scripts and upstream merges depend on them.
