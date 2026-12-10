#!/bin/sh
# Default build: native C. See tools/build-native.sh for sysroot requirements.
set -eu
exec sh "$(dirname "$0")/tools/build-native.sh" "$@"
