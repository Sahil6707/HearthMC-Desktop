**Windows x64 preview • Terminal startup**

Use **Hearth.exe** under Assets. Check its SHA-256 against SHA256SUMS.txt. Close previous versions first. Existing profiles stay in place.

* Launching Hearth opens a console menu. No browser opens and no dashboard listens unless you explicitly select W and visit its address.
* Choose **N** to create a world, **E** to edit, **S** to save, and **R** to review the EULA and start. Enter **stop** to shut down.
* New worlds default to 3 GiB maximum Java heap, 4 players, view 6 and simulation 4. Saved profiles retain their settings.
* Hosting waits for AC power if Windows reports battery operation. The free RAM check reserves 2 GiB beyond the selected heap. This is a startup check, not a hard system memory limit.
* The optional dashboard skips idle and hidden-tab polling. Its log history and request overlap are limited.

A display timeout was reported during setup on v0.1.0. The cause is unknown. This release reduces startup work and does not repair a graphics driver. If your system experienced a freeze, do not try to reproduce it.

[Setup and backup guide](https://github.com/Sahil6707/HearthMC-Desktop#readme) • Unsigned preview. Real gameplay and mobile cross-play remain unverified.
