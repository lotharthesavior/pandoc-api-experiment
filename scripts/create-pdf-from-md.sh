#!/bin/bash

curl -X POST http://localhost:8182/ \
  -H "Content-Type: text/markdown" \
  -H "Accept: application/pdf" \
  --data-binary @example.md \
  > output.pdf
