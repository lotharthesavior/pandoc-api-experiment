#!/bin/bash

curl -X POST http://localhost:8182/ \
  -H "Content-Type: text/html" \
  -H "Accept: application/pdf" \
  --data-binary @example.html \
  > output-html.pdf

