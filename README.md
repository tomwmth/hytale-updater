# Hytale Updater

The Hytale Launcher is distributed as a monolothic binary that always attempts to automatically update itself in place - this functionality cannot be disabled. While not an issue for the official Flatpak bundle, this requires either running the launcher with elevated privileges or installing it in the users home directory. Neither of these options are viable on most Linux distributions.

This project implements a basic wrapper program that handles the automatic updates externally, similar to how the [Minecraft Launcher](https://aur.archlinux.org/packages/minecraft-launcher) works. It can be installed in non-user owned locations (e.g. `/usr/bin`) and manages the installed launcher binary at `$XDG_DATA_HOME/Hytale` which is hardcoded within the launcher.
