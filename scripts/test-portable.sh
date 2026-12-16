#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
GO111MODULE=off go test channel.go channel_test.go inventory.go inventory_test.go cache_progress.go cache_progress_test.go exit_policy.go exit_policy_test.go gradient.go gradient_test.go storage_pointer.go storage_pointer_test.go storage_probe.go storage_probe_test.go dlss_core.go dlss_core_test.go dlss_download.go dlss_download_test.go provider.go provider_test.go settings_profile.go settings_profile_test.go config_choices.go config_choices_test.go
