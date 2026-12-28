# Hearth Desktop

Create a Minecraft server from a Windows app. Set up the world, click **Start server**, and pick it from **Saved servers** next time. Only the host needs Hearth. Friends join through Minecraft.

**[Download Hearth.exe for Windows x64](https://github.com/Sahil6707/HearthMC-Desktop/releases/download/v0.3.0/Hearth.exe)** · [Release notes and checksum](https://github.com/Sahil6707/HearthMC-Desktop/releases/tag/v0.3.0) · [MIT license](LICENSE)

**Upgrading?** Stop your running server, close Hearth and replace the executable. Saved profiles stay in place. If you used a command to enable Keep Inventory previously, turn on the new checkbox before the first start.

![Windows test capture with the New server, Save settings and Start server buttons visible](https://github.com/Sahil6707/HearthMC-Desktop/releases/download/v0.3.0/Hearth-preview.png)

## Your first server

1. Close any earlier copy of Hearth. On the release page choose **Assets → Hearth.exe**. This preview is unsigned. Check the SHA-256 against **SHA256SUMS.txt** before opening the file.
2. Double-click **Hearth.exe**. Choose **New server** or use the blank profile on first launch. Pick a name, seed, difficulty, game mode and player limit. Leave the seed empty for a random world.
3. Click **Start server**. Hearth saves your settings before the memory check or downloads. Read the [Minecraft EULA](https://www.minecraft.net/eula) before accepting. The first launch downloads Java 21, Paper and the selected plugins. Allow a few minutes and keep the app open.
4. Wait for **Online** and open **Connection & logs**. Join from this PC using `localhost:25565` with the default port. Click **Copy LAN** to share addresses on your trusted private network. The default ports are TCP 25565 for Java and UDP 19132 for Bedrock. Check for the Geyser listener before joining from a phone.
5. Click **Stop safely** and wait for **Stopped**. Next time just select the saved server and click **Start server**.

## World settings

Stop your server before changing settings. Each saved profile remembers its own choices.

- **Keep inventory on death** applies to the Overworld, Nether and End. After Paper loads, Hearth sends the checked or unchecked rule to all three dimensions. Unchecked means off. In **Connection & logs**, check the three responses before playing. You can query one dimension with `minecraft:execute in minecraft:the_nether run minecraft:gamerule minecraft:keep_inventory`. Replace `the_nether` with `overworld` or `the_end` to check the others.
- **TLauncher / Offline Java** allows unverified Java names. Use only on an isolated LAN with trusted friends. Leave it off for verified accounts. **Back up server** before changing this on a generated world. Switching modes can change player IDs, making inventories, achievements and permissions appear missing. Keep Inventory cannot transfer data between player IDs.

## Managing servers

- **Save settings** stores a profile without starting Java. The last saved server opens automatically. Each profile keeps separate world files. Run one server at a time.
- **Advanced** controls memory, view distance, simulation, port, spawn protection and world rules. Default heap is 3 GiB with four slots, view 6 and simulation 4. You can host on battery. Hearth requires at least the selected heap plus 2 GiB of available RAM at startup. These checks cannot guarantee performance or prevent graphics timeouts.
- **Open storage** shows the local data folder. **Back up server** creates a ZIP of the stopped world and saved settings. Only saved changes are included. Seed, terrain and structures are locked after generation.
- Keep verified accounts enabled. To restrict access, enable **Allow listed players only** and send `whitelist add ExactName` from Connection & logs for each Java player.
- If multiple addresses appear, use the one matching your friends’ network. Some guest networks isolate devices. For remote friends use a private VPN with verified membership and the host VPN address. Hearth does not open firewall rules or create an internet tunnel.

This version uses a native window with no browser dashboard or terminal. A display timeout was reported with the older browser-based v0.1.0. Its cause is unknown. This update does not repair graphics drivers.

## Compatibility and data

ViaVersion and ViaBackwards 5.13.2 translate compatible Java protocols. Use vanilla Java 1.21.11 as the baseline. Bedrock support uses Geyser build 1358 and Floodgate build 143. Check the console for the Geyser listener. If asked for Java login on mobile, stop and check plugins/Geyser-Spigot/config.yml for auth-type: floodgate and restart. Future client updates can require newer plugins. The managed jars are pinned and rechecked on launch. Update assets.txt with URLs and matching hashes from upstream and rebuild to change versions. To refresh Java, exit and rename the runtime folder before starting again.

Offline Java turns off account verification. Anyone with access can take another player's name and permissions. Whitelisting cannot fix this. Use only on a trusted isolated LAN with no public access, port forwarding or operator accounts. This does not provide a game license, launcher, skin service or Bedrock login bypass. Use a separate world for verified accounts.

Open storage shows `%APPDATA%\HearthMC`. Each world has a profile.json, managed server.properties regenerated at start, plugins, logs and game data. Existing players can retain their game mode unless Force is enabled. Some gameplay changes require console commands. Backups are private ZIPs containing world dimensions, profile and access lists. To restore, exit Hearth, move the original world-NAME folder aside, recreate that folder and extract the ZIP into it. Plugin files, plugin data and keys are excluded. Keep separate copies of those if needed. Never publish the application data directory.

## Build and contribute

Use Go 1.25.5 or newer. On Windows x64, run these commands in the repository folder.

```powershell
go test ./...
go build -trimpath -buildvcs=false -ldflags="-s -w -H=windowsgui" -o Hearth.exe .
```

Pull requests are welcome. For bug reports, include your Windows version, game edition, client version and relevant console errors. Remove private addresses, usernames and keys first.

This preview targets Paper 1.21.11. Windows gameplay and phone-to-PC connections have not been verified. Client support and performance vary. Hearth is independent of Mojang, Microsoft and the plugin authors. The MIT license covers Hearth's code. Third-party downloads retain their own licenses. No Minecraft binaries are bundled.
