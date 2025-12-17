#!/bin/bash

# Prepend watermark LaTeX headers to the markdown content
{
  cat << 'EOF'
---
header-includes: |
  \usepackage{draftwatermark}
  \SetWatermarkText{CONFIDENTIAL}
  \SetWatermarkScale{0.5}
  \SetWatermarkColor[gray]{0.9}
---

EOF
  cat example.md
} | curl -X POST http://localhost:8182/ \
  -H "Content-Type: text/markdown" \
  -H "Accept: application/pdf" \
  --data-binary @- \
  > watermarked.pdf

echo "Done → watermarked.pdf"
