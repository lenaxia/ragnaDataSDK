#!/usr/bin/env python3
import re
import glob


def fix_test_file(filepath):
    with open(filepath, "r") as f:
        content = f.read()

    original = content

    # Remove duplicate FormulaModeRenewal parameters
    content = re.sub(
        r", calculator\.FormulaModeRenewal, calculator\.FormulaModeRenewal\)",
        ", calculator.FormulaModeRenewal)",
        content,
    )

    # Fix function signatures that got mangled
    content = re.sub(
        r"func (Benchmark\w+)\(b \*testing\.B, calculator\.FormulaModeRenewal\)",
        r"func \1(b *testing.B)",
        content,
    )
    content = re.sub(
        r"func (Test\w+)\(t \*testing\.T, calculator\.FormulaModeRenewal\)",
        r"func \1(t *testing.T)",
        content,
    )

    if content != original:
        with open(filepath, "w") as f:
            f.write(content)
        print(f"Fixed: {filepath}")
    else:
        print(f"No changes needed: {filepath}")


# Fix all test files
for filepath in glob.glob(
    "/home/mikekao/personal/goKoreCalcSDK/internal/calculator/*_test.go"
):
    fix_test_file(filepath)

print("Done!")
