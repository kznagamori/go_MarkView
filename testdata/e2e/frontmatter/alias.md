---
title: Alias sample
base: &base {x: 1, y: 2}
merged:
  <<: *base
  y: 3
---



# 別名を使った Front Matter

このファイルは、別名（`&` と `*`）を使った YAML の Front Matter（G21。E2E-413 の手順 10）の検証用です（E2E-012）。MarkView は表にし、`merged` は `x` が 1、`y` が 3 の横の表になります。**GitHub は表にせず、エラーと原文を出します**——受け入れた違いです（MD-003, MD-073）。
