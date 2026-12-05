# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0

# Source this file once per job to use disposable credentials and a unique baseline.
export REHEARSAL_ADMIN_PASSWORD="$(openssl rand -hex 24)"
export REHEARSAL_DB_PASSWORD="$(openssl rand -hex 24)"
export REHEARSAL_API_TOKEN="$(openssl rand -hex 24)"
export REHEARSAL_SECRET_KEY="$(openssl rand -hex 48)"
export REHEARSAL_BASELINE_FILE="$(mktemp "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/rehearse-baseline.XXXXXXXX")"
