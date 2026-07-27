#!/usr/bin/env bash
#
# openresourcebuild system setup: group, PAM service, and initial admin
# user. Idempotent; safe to re-run.
#
set -euo pipefail

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------
OPENRESOURCEBUILD_GROUP="openresourcebuild"
OPENRESOURCEBUILD_DEFAULT_ADMIN_USER="openresourcebuild-admin"
OPENRESOURCEBUILD_PAM_SERVICE="openresourcebuild"
OPENRESOURCEBUILD_PAM_FILE="/etc/pam.d/${OPENRESOURCEBUILD_PAM_SERVICE}"
OPENRESOURCEBUILD_CONFIG_DIR="/etc/openresourcebuild"
OPENRESOURCEBUILD_CONFIG_FILE="${OPENRESOURCEBUILD_CONFIG_DIR}/config.yaml"
NOLOGIN_SHELL="$(command -v nologin || echo /usr/sbin/nologin)"

# ---------------------------------------------------------------------------
# Required tools
# ---------------------------------------------------------------------------
for cmd in id getent groupadd useradd usermod chpasswd install mkdir mktemp cmp; do
    if ! command -v "${cmd}" >/dev/null 2>&1; then
        echo "Error: required command '${cmd}' not found in PATH." >&2
        exit 1
    fi
done

# ---------------------------------------------------------------------------
# Must run as root: group/user creation and /etc/pam.d writes require it.
# ---------------------------------------------------------------------------
if [ "$(id -u)" -ne 0 ]; then
    echo "Error: this script must be run as root." >&2
    exit 1
fi

pam_tmp=""
cleanup() {
    [ -n "${pam_tmp}" ] && rm -f "${pam_tmp}"
}
trap cleanup EXIT

# random_string prints a random, high-entropy string to stdout. Prefers
# /dev/urandom (always available on Linux) over external tools.
random_string() {
    tr -dc 'A-Za-z0-9' < /dev/urandom | head -c "${1:-24}"
}

# ---------------------------------------------------------------------------
# 1. Create the openresourcebuild group (idempotent)
# ---------------------------------------------------------------------------
if getent group "${OPENRESOURCEBUILD_GROUP}" >/dev/null 2>&1; then
    echo "Group '${OPENRESOURCEBUILD_GROUP}' already exists, skipping."
else
    groupadd "${OPENRESOURCEBUILD_GROUP}"
    echo "Created group '${OPENRESOURCEBUILD_GROUP}'."
fi

# ---------------------------------------------------------------------------
# 2. Install the PAM service file (always written, so config updates apply)
# ---------------------------------------------------------------------------
pam_tmp="$(mktemp)"
cat > "${pam_tmp}" <<EOF
# Managed by install.sh -- do not edit by hand.
# Only members of the '${OPENRESOURCEBUILD_GROUP}' group may authenticate.
auth      requisite   pam_succeed_if.so user ingroup ${OPENRESOURCEBUILD_GROUP} quiet
auth      required    pam_unix.so
account   required    pam_unix.so
account   required    pam_succeed_if.so user ingroup ${OPENRESOURCEBUILD_GROUP} quiet
password  required    pam_unix.so sha512 shadow
session   required    pam_unix.so
EOF

if [ -f "${OPENRESOURCEBUILD_PAM_FILE}" ] && cmp -s "${pam_tmp}" "${OPENRESOURCEBUILD_PAM_FILE}"; then
    echo "PAM service '${OPENRESOURCEBUILD_PAM_FILE}' already up to date, skipping."
else
    install -m 644 -o root -g root "${pam_tmp}" "${OPENRESOURCEBUILD_PAM_FILE}"
    echo "Installed PAM service file '${OPENRESOURCEBUILD_PAM_FILE}'."
fi

# ---------------------------------------------------------------------------
# 3. Install the default config file (only if missing; never overwrite an
#    operator's existing config)
# ---------------------------------------------------------------------------
if [ -f "${OPENRESOURCEBUILD_CONFIG_FILE}" ]; then
    echo "Config file '${OPENRESOURCEBUILD_CONFIG_FILE}' already exists, leaving it untouched."
else
    mkdir -p -m 755 "${OPENRESOURCEBUILD_CONFIG_DIR}"
    config_tmp="$(mktemp)"
    cat > "${config_tmp}" <<EOF
# openresourcebuild configuration. See config/config.go for available fields.
pam_service: ${OPENRESOURCEBUILD_PAM_SERVICE}
app_port: "8080"
# cookie_secret encrypts session cookies. Set once and keep it stable —
# rotating it invalidates every session issued under the old value.
cookie_secret: "$(random_string 32)"
EOF
    install -m 644 -o root -g root "${config_tmp}" "${OPENRESOURCEBUILD_CONFIG_FILE}"
    rm -f "${config_tmp}"
    echo "Installed default config file '${OPENRESOURCEBUILD_CONFIG_FILE}'."
fi

# ---------------------------------------------------------------------------
# 4. Create the initial admin user (idempotent)
# ---------------------------------------------------------------------------
read -rp "Admin username [${OPENRESOURCEBUILD_DEFAULT_ADMIN_USER}]: " admin_user
admin_user="${admin_user:-${OPENRESOURCEBUILD_DEFAULT_ADMIN_USER}}"

if getent passwd "${admin_user}" >/dev/null 2>&1; then
    echo "User '${admin_user}' already exists, leaving password untouched."
    # Ensure the user is in the right primary group even on re-runs.
    if [ "$(id -gn "${admin_user}")" != "${OPENRESOURCEBUILD_GROUP}" ]; then
        usermod -g "${OPENRESOURCEBUILD_GROUP}" "${admin_user}"
        echo "Corrected primary group for '${admin_user}'."
    fi
else
    admin_password=""
    admin_password_confirm=""
    while true; do
        read -rsp "Admin password: " admin_password
        echo
        read -rsp "Confirm admin password: " admin_password_confirm
        echo

        if [ -z "${admin_password}" ]; then
            echo "Password must not be empty." >&2
            continue
        fi
        if [ "${admin_password}" != "${admin_password_confirm}" ]; then
            echo "Passwords do not match, try again." >&2
            continue
        fi
        break
    done

    useradd --no-create-home -N \
        -g "${OPENRESOURCEBUILD_GROUP}" \
        -s "${NOLOGIN_SHELL}" \
        -c "openresourcebuild administrator" \
        "${admin_user}"

    echo "${admin_user}:${admin_password}" | chpasswd
    unset admin_password admin_password_confirm

    echo "Created user '${admin_user}'."
fi

echo "openresourcebuild system setup complete."
