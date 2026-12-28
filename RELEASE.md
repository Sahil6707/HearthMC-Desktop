**Hearth v0.2.1 • Windows x64 button fix**

Replace v0.2.0 with **Hearth.exe** from Assets. Check SHA256SUMS.txt before opening the unsigned preview. Close the old app first. Your saved servers remain in %APPDATA%\\HearthMC.

- Standard Windows buttons replace the broken custom drawing code. New server, all three tabs, backup, storage, Save settings, Stop safely and Start server have visible labels.
- The release test now checks button pixels, saving, backup and reopening settings. It exercises start and stop through a simulated server.
- A separate Windows test downloads Java and the managed files and checks that Paper reaches its license prompt. No multiplayer session was tested.

Pick your settings and click **Start server**. Leave Offline Java off outside an isolated trusted LAN. If startup fails, check **Connection & logs** for the error.

[Setup guide](https://github.com/Sahil6707/HearthMC-Desktop#readme)
