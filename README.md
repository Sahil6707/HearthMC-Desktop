# Hearth for Windows

Host a Minecraft world from your own PC. Use the console or optional local dashboard to choose a seed, set difficulty, adjust memory, back up worlds and share join details. Only the host needs Hearth. Friends join through Minecraft.

**[Download Hearth.exe for Windows x64](https://github.com/Sahil6707/HearthMC-Desktop/releases/download/v0.1.1/Hearth.exe)** · [Release notes and SHA-256 checksum](https://github.com/Sahil6707/HearthMC-Desktop/releases/tag/v0.1.1) · [MIT license](LICENSE)

> **Startup change** • Use v0.1.1 instead of v0.1.0. A Windows display timeout was reported during setup on v0.1.0. Its cause is unknown. The new default path avoids the browser entirely. Do not try to reproduce a freeze.

## Download and start

1. Open [Releases](https://github.com/Sahil6707/HearthMC-Desktop/releases) and expand **Assets** under **Hearth v0.1.1**. Pick **Hearth.exe**. The source archives are for developers.
2. This preview is unsigned. To check your download, run `Get-FileHash .\Hearth.exe -Algorithm SHA256` in PowerShell from your download folder and compare it with **SHA256SUMS.txt** from the same release. If the hashes differ, stop.
3. Close older copies and double-click **Hearth.exe**. The terminal is the main interface. Nothing starts hosting automatically. Keep it open.

## Create your first world

1. Type **N** and press Enter. Name the world. To reopen an existing world, enter its number instead. Use **E** to edit, then press Enter to keep each setting you want. **S** saves without starting Java. New profiles use 3 GiB maximum heap, four slots, view 6 and simulation 4.
2. Connect the charger and choose **R**. Hearth checks before setup and again before Java starts. It blocks a start if Windows reports battery use or available RAM is below the heap plus 2 GiB. Other programs, the game and Java overhead can still use more memory. No power settings change. Keep verified accounts enabled. Enable the whitelist for private games.
3. Review the [Minecraft EULA](https://www.minecraft.net/eula). If you agree, type **AGREE**. First startup downloads Temurin Java 21, Paper and plugins. Wait for Paper's **Done** message and check for plugin errors.
4. Add Java friends with whitelist add ExactName in the console. For Bedrock use floodgate's fwhitelist add Gamertag if available. Use list to check players. Join locally with localhost:25565. Friends on the same private network use the host LAN IP with TCP 25565 for Java or UDP 19132 for Bedrock. Pick the adapter connected to your friends if several addresses appear. Guest or hostel Wi-Fi may isolate devices. For remote friends use a private VPN with separate verified membership and the host VPN IP. The app does not create a tunnel, edit firewall rules or forward ports.
5. Enter **stop** and wait for **Stopped**. Use **B** for a backup, Enter to return to the world list and **Q** to exit. Never close the console while a world is running.

## Optional web controls

Choose **W** from the initial menu only if you want the dashboard. Manually open the printed loopback URL on the host PC. Use **Refresh** for changes made in another window. The panel skips automatic refreshes while stopped or hidden. Click **Stop safely** and wait for **Stopped** before choosing **Exit app**. Closing a tab alone leaves the server running.

## Compatibility and data

ViaVersion and ViaBackwards 5.13.2 translate compatible Java protocols. Use vanilla Java 1.21.11 as the baseline. Bedrock support uses Geyser build 1358 and Floodgate build 143. Check the console for the Geyser listener. If asked for Java login on mobile, stop and check plugins/Geyser-Spigot/config.yml for auth-type: floodgate and restart. Future client updates can require newer plugins. The managed jars are pinned and rechecked on launch. Update assets.txt with URLs and matching hashes from upstream and rebuild to change versions. To refresh Java, exit and rename the runtime folder before starting again.

Offline Java turns off account verification. Anyone with access can take another player's name and permissions. Whitelisting cannot fix this. Use only on a trusted isolated LAN with no public access, port forwarding or operator accounts. This does not provide a game license, launcher, skin service or Bedrock login bypass. Use a separate world for verified accounts.

Open files shows %APPDATA%/HearthMC. Each world has a profile.json, managed server.properties regenerated at start, plugins, logs and game data. Existing players can retain their game mode unless Force is enabled. Some gameplay changes require console commands. Backups are private ZIPs containing world dimensions, profile and access lists. To restore, exit Hearth, move the original world-NAME folder aside, recreate that folder and extract the ZIP into it. Plugin files, plugin data and keys are excluded. Keep separate copies of those if needed. Never publish the application data directory.

## Build and contribute

Use Go 1.25.5 or newer. On Windows x64, run these commands in the repository folder.

```powershell
go test ./...
go build -trimpath -buildvcs=false -ldflags="-s -w" -o Hearth.exe .
```

Pull requests are welcome. For bug reports, include your Windows version, game edition, client version and relevant console errors. Remove private addresses, usernames and keys first.

This preview targets Paper 1.21.11. Windows gameplay and phone-to-PC connections have not been verified. Client support and performance vary. Hearth is independent of Mojang, Microsoft and the plugin authors. The MIT license covers Hearth's code. Third-party downloads retain their own licenses. No Minecraft binaries are bundled.
