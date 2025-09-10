# DeltaDiff – Watch Package

The **Watch** package in DeltaDiff monitors files in real-time and automatically generates **delta files** that capture line-by-line differences whenever a file changes.  

It is built on top of [fsnotify](https://github.com/fsnotify/fsnotify) for efficient file monitoring and uses a **Longest Common Subsequence (LCS)** algorithm to compute precise diffs.

---

## ✨ Features

- 🔍 **Real-Time Monitoring**  
  Watches any file for changes and reacts instantly.

- 📄 **Delta File Generation**  
  Creates a companion file (`*_diff.txt`) where diffs are written.

- ⚡ **Line-Level Diffing**  
  Uses **LCS** to calculate changes with minimal noise.

- 🎨 **Readable Output**  
  Side-by-side view of BEFORE / AFTER with `+` (added) and `-` (deleted) markers.

- 🧹 **Automatic Cleanup**  
  Cleans up watchers and deletes delta files when finished.

---
