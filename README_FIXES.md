# Blutter Fixes for Dart 3.11.0 + OpenBudget Analysis

This repository contains fixes for building Blutter with Dart 3.11.0 SDK, which introduced C++20 features not compatible with some build environments.

## Fixes Included

1. **Dart SDK 3.11.0 Compilation Fixes** (`patches/v3.11.0/`):
   - Replaced C++20 `std::bit` functions with portable implementations in `runtime/platform/utils.h`.
   - Fixed `kNumberOfReservedCpuRegisters` constant in `runtime/vm/constants_arm64.h`.
   - Fixed `Thread` struct array size in `runtime/vm/thread.h`.
   - Disabled offset verification checks in `runtime/vm/dart.cc` to bypass runtime errors.

2. **OpenBudget Analysis**:
   - `OPENBUDGET_ANALYSIS.md`: Complete reverse engineering of the OpenBudget voting API.

## How to Apply Patches

If you are building Blutter for Dart 3.11.0:
1. Run `blutter.py` once to download the Dart SDK.
2. Apply the patch file:
   ```bash
   patch -p0 < dart_3.11.0.patch
   ```
   Or manually copy files from `patches/v3.11.0/` to `dartsdk/v3.11.0/`.
3. Re-run `blutter.py`.
