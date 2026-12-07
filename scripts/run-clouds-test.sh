#!/usr/bin/env bash
# One-line runner for clouds-test (Linux / macOS).
#   curl -fsSL --proto '=https' https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/scripts/run-clouds-test.sh | bash
# Forward arguments to clouds-test:  ... | bash -s -- <args>
#
# Resolves the latest official Release tag once, downloads the artifact for the
# native architecture plus SHA256SUMS from that tag, verifies SHA-256, extracts
# only the `clouds-test` executable into a private temp dir, runs it, then
# removes the temp dir. Nothing is installed; no privileges are used.
#
# The enclosing block must parse before Bash runs any part of it.
{
run_clouds_test() {
  local REPO="cyber-tao/clouds_test"
  local BASE="https://github.com/${REPO}/releases"
  local tmp="" rc=0

  _ct_fail() { printf 'clouds-test: %s\n' "$*" >&2; }

  _ct_cleanup() {
    if [ -n "${tmp}" ] && [ -d "${tmp}" ]; then
      rm -rf -- "${tmp}"
    fi
  }

  # Run the real work in a subshell: `exit` here never touches the caller's shell,
  # and the EXIT trap removes the temp dir on success, failure and Ctrl-C / SIGTERM.
  (
    set -u
    command -v curl >/dev/null 2>&1 || { _ct_fail "curl is required"; exit 1; }
    command -v tar >/dev/null 2>&1 || { _ct_fail "tar is required"; exit 1; }

    # --- platform / native architecture ---
    local_os="$(uname -s)"
    machine="$(uname -m)"
    case "${local_os}" in
      Linux) os=linux ;;
      Darwin) os=darwin ;;
      *) _ct_fail "unsupported OS: ${local_os} (use run-clouds-test.ps1 on Windows)"; exit 1 ;;
    esac
    case "${machine}" in
      x86_64|amd64) arch=amd64 ;;
      aarch64|arm64) arch=arm64 ;;
      *) _ct_fail "unsupported architecture: ${machine}"; exit 1 ;;
    esac
    if [ "${os}" = darwin ] && [ "${arch}" = amd64 ]; then
      # Shell running under Rosetta reports x86_64 on Apple Silicon.
      if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then
        arch=arm64
      fi
    fi
    asset="clouds-test-${os}-${arch}.tar.gz"

    # --- private temp dir, always cleaned ---
    umask 077
    tmp="$(mktemp -d "${TMPDIR:-/tmp}/clouds-test.XXXXXXXX")" || { _ct_fail "cannot create temp dir"; exit 1; }
    trap '_ct_cleanup' EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM HUP
    _curl() {
      curl -q -fsSL --proto '=https' --proto-redir '=https' --tlsv1.2 \
        --connect-timeout 10 --max-time "$1" --max-redirs 5 "${@:2}"
    }

    # --- resolve latest official release tag once (pins all downloads) ---
    final_url="$(_curl 30 -I -o /dev/null -w '%{url_effective}' "${BASE}/latest")" \
      || { _ct_fail "cannot resolve the latest release"; exit 1; }
    case "${final_url}" in
      "${BASE}/tag/"*) tag="${final_url#"${BASE}/tag/"}" ;;
      *) _ct_fail "no published release found for ${REPO}"; exit 1 ;;
    esac
    case "${tag}" in
      ''|*[!A-Za-z0-9._+-]*|[!A-Za-z0-9]*) _ct_fail "unexpected release tag"; exit 1 ;;
    esac
    [ "${#tag}" -le 64 ] || { _ct_fail "unexpected release tag"; exit 1; }
    printf 'clouds-test: release %s (%s/%s)\n' "${tag}" "${os}" "${arch}" >&2

    archive="${tmp}/${asset}"
    sums="${tmp}/SHA256SUMS"
    _curl 30 --max-filesize 1048576 -o "${sums}" "${BASE}/download/${tag}/SHA256SUMS" \
      || { _ct_fail "download failed: SHA256SUMS"; exit 1; }
    _curl 120 --max-filesize 33554432 -o "${archive}" "${BASE}/download/${tag}/${asset}" \
      || { _ct_fail "download failed: ${asset}"; exit 1; }

    expected="$(awk -v n="${asset}" '
      { sub(/\r$/, "") }
      ($2 == n || $2 == "*" n) { checksum = tolower($1); count++ }
      END { if (count != 1) exit 1; print checksum }
    ' "${sums}")" || { _ct_fail "expected exactly one checksum for ${asset}"; exit 1; }
    case "${expected}" in
      *[!0-9a-f]*|'') _ct_fail "malformed checksum entry"; exit 1 ;;
    esac
    [ "${#expected}" -eq 64 ] || { _ct_fail "malformed checksum entry"; exit 1; }

    if command -v sha256sum >/dev/null 2>&1; then
      actual="$(sha256sum "${archive}" | awk '{ print tolower($1) }')"
    elif command -v shasum >/dev/null 2>&1; then
      actual="$(shasum -a 256 "${archive}" | awk '{ print tolower($1) }')"
    elif command -v openssl >/dev/null 2>&1; then
      actual="$(openssl dgst -sha256 "${archive}" | awk '{ print tolower($NF) }')"
    else
      _ct_fail "sha256sum, shasum or openssl is required"; exit 1
    fi
    [ "${actual}" = "${expected}" ] || { _ct_fail "SHA-256 mismatch for ${asset}; refusing to run"; exit 1; }

    member="$(tar -tzf "${archive}")" || { _ct_fail "cannot read archive"; exit 1; }
    case "${member}" in
      clouds-test|./clouds-test) ;;
      *) _ct_fail "expected an archive containing only clouds-test"; exit 1 ;;
    esac
    entry="$(tar -tvzf "${archive}")" || { _ct_fail "cannot read archive entry"; exit 1; }
    case "${entry}" in
      -*) ;;
      *) _ct_fail "clouds-test in archive is not a regular file"; exit 1 ;;
    esac
    exe="${tmp}/clouds-test"
    # Stream the file contents without restoring archive paths or metadata.
    tar -xOzf "${archive}" "${member}" >"${exe}" && [ -s "${exe}" ] \
      || { _ct_fail "could not extract clouds-test"; exit 1; }
    chmod 700 "${exe}" || exit 1

    # --- run as a child (so cleanup still happens); stdin must not be the script pipe ---
    if { : </dev/tty; } 2>/dev/null; then
      "${exe}" "$@" </dev/tty
    else
      "${exe}" "$@" </dev/null
    fi
  )
  rc=$?
  return "${rc}"
}

run_clouds_test "$@"
}
