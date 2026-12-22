#!/bin/sh
# High-entropy credential formats only - no generic password=/secret=
# pattern, since this repo carries dev placeholders on purpose.
SECRET_PATTERNS='-----BEGIN ((RSA|EC|DSA|OPENSSH|PGP) )?PRIVATE KEY|AKIA[0-9A-Z]{16}|ghp_[0-9A-Za-z]{36}|gho_[0-9A-Za-z]{36}|github_pat_[0-9A-Za-z_]{22,}|glpat-[0-9A-Za-z_-]{20}|AIza[0-9A-Za-z_-]{35}|xox[baprs]-[0-9A-Za-z-]{10,}|sk-[A-Za-z0-9]{32,}|AccountKey=[A-Za-z0-9+/=]{60,}'
