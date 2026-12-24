# QUANTIXA User Manual

QUANTIXA runs AI agents that carry out penetration tests. You describe a target and a goal, approve
the risky steps, and get findings with evidence and a report.

It has three parts:

| Part | What it is | Where it runs |
| --- | --- | --- |
| **Server** | Runs the agents and tools, stores all data, serves the web console | Your Windows PC, another computer or a cloud machine |
| **Windows app** | Sets up a server on your PC and opens its console, or opens a server that runs elsewhere | Your PC |
| **Android app** | Opens the server's console on your phone | Your phone |

You need one server. Without a server, only the offline demo in the apps works.

> **Test only what you are allowed to test.** Get written permission from the system's owner before
> you start, and stay inside the agreed scope. You are responsible for how you use QUANTIXA.

## Contents

1. [Install the server](#1-install-the-server)
2. [First sign-in](#2-first-sign-in)
3. [Connect an AI model](#3-connect-an-ai-model)
4. [Install the Android app](#4-install-the-android-app)
5. [Run your first test](#5-run-your-first-test)
6. [Approve or deny risky actions](#6-approve-or-deny-risky-actions)
7. [Review findings and reports](#7-review-findings-and-reports)
8. [What each menu item does](#8-what-each-menu-item-does)
9. [Look after the server](#9-look-after-the-server)
10. [Fix common problems](#10-fix-common-problems)

## 1. Install the server

Choose one way:

- [On a Windows PC](#on-a-windows-pc), with the Windows app. You need no commands.
- [On Linux, macOS or a cloud machine](#on-linux-macos-or-a-cloud-machine), with a script.

If your company already has a server, you only need its address: see
[Connect to your server](#connect-to-your-server).

### On a Windows PC

You need:

- 64-bit Windows 10 version 22H2, or Windows 11 version 23H2 or later
- 8 GB of memory (16 GB is better) and about 30 GB of free disk space
- [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/), which runs the
  server. It is free for personal use, and for businesses with fewer than 250 employees and less
  than $10 million in yearly revenue. Others
  [need a paid plan](https://docs.docker.com/subscription/desktop-license/).

Steps:

1. Install Docker Desktop with its default settings. Restart the PC if it asks you to. Then open
   Docker Desktop once and accept its terms. You can skip its sign-in.
2. Copy `QUANTIXA.exe` to a folder where it can stay, such as **Documents**, and open it.
3. If you see **Windows protected your PC**, select **More info**, then **Run anyway**. Windows
   shows this for apps from publishers it does not know.
4. Under **Run on this PC**, select **Start**.

<img src="../screenshots/windows-start.png" alt="Start page of the Windows app" width="340">

The first start downloads several gigabytes and builds the server, which can take up to an hour. You
can use the PC in the meantime, but keep the window open. If something goes wrong, the app tells you
what to do. **Try again** continues where it stopped.

When the server is ready, the app opens the page where you choose your password. Continue with
[First sign-in](#2-first-sign-in).

From then on, open QUANTIXA to start the server and see the console. When you close the window, the
app asks whether to stop the server. Choose **Yes** to stop it and every running test. Choose **No**
to let tests continue in the background. They pause when the PC sleeps or is switched off.

The **QUANTIXA** menu at the top reloads the page, stops the server, or takes you back to the start
page, where you can also connect to another server or try the offline demo.

### On Linux, macOS or a cloud machine

You need:

- [Docker](https://docs.docker.com/get-docker/), including Compose v2 and buildx (Docker Desktop has
  both)
- ports 8787 and 8788 free

Run:

```bash
git clone https://github.com/psudobeast/artex.git
cd artex
./install.sh
```

Choose **1) all-Docker**. The script builds QUANTIXA, starts it and prints its address.

- **macOS with Docker Desktop:** follow
  [Docker Desktop on Windows and macOS](../INSTALL.md#docker-desktop-on-windows-and-macos).
- **Other ways to install:** see [INSTALL.md](../INSTALL.md).

Build from this repository, as shown above. The ready-made images named `ghcr.io/baarai/artex` come
from the original project and still show its name, ARTEX.

You will also see `artex` in commands, file names and settings such as `ARTEX_BIND_ADDR`. Those
technical names are unchanged on purpose.

## 2. First sign-in

**In the Windows app**, the setup page opens by itself. Choose a password of at least 12 characters
and select **Set password and sign in**.

**On any other server:**

1. On the server, open <http://localhost:8787>.
2. The setup page asks for a one-time token. To see it, run:

   ```bash
   docker compose logs artex | grep "Setup token"
   ```

3. Paste the token and choose a password of at least 12 characters.

After that, sign in with the username **QUANTIXA** (already filled in) and your password. The
**Sign in** button works only after you tick **I have read and agree to Terms of Use**.

If you upgraded from ARTEX, your password stays the same. Only the username changed.

To change your password or language later, use the account menu at the bottom of the side menu and the
layout settings at the top of the page.

## 3. Connect an AI model

The agents cannot work until a model is connected. You need an API key from an AI provider, such as
Anthropic or OpenAI.

1. Open **AI & Tools → LLM** and select **Create**.
2. Enter a name, then choose the **Format** (your provider) and the **Model**.
3. Paste your **API Key**. Fill in **Base URL** only if your provider gave you one.
4. Select **Test connection**, then **Create**.
5. On the new card, select **Set as active**.

The model provider charges you for use, and it receives the information the agents work with. Check
that your agreement with the target's owner allows this.

## 4. Install the Android app

You need Android 8.0 or later.

1. Copy `QUANTIXA-1.0.0.apk` to your phone and tap it.
2. If Android asks, allow your browser or file manager to **install unknown apps**. Play Protect may
   also warn you, because the app does not come from the Play Store.
3. Open **QUANTIXA**.

<img src="../screenshots/android-connect.png" alt="Address screen of the Android app" width="220">

### Look around with the demo

Tap **Try the offline demo**. It shows made-up data, works without a connection and tests nothing.
Changes you make in it are not real.

### Connect to your server

A new server accepts connections only from its own computer. Choose one way to reach it from your
phone, or from the Windows app on another PC:

**HTTPS address (recommended).** Put a reverse proxy with a certificate in front of the server. The
[README](../README.md#reverse-proxy-deployment-https--exposing-only-443) has a ready-made nginx
example. In the app, enter an address such as `https://quantixa.example.com`.

**Private network or VPN.** Both devices must be in the same network, such as your office Wi-Fi.

1. Open the `.env` file of the server in a text editor. In the Windows app, select
   **QUANTIXA → Open the server's folder** and open `.env` with Notepad.
2. Add this line at the end and save the file:

   ```bash
   ARTEX_BIND_ADDR=0.0.0.0
   ```

3. Restart the server. In the Windows app, select **QUANTIXA → Stop the server on this PC**, then
   **Start**. On any other server, run `docker compose up -d artex`.
4. Find the server's network address. On Windows, open **Settings → Network & internet**, select
   the properties of your network and look for **IPv4 address**.
5. In the app, enter this address with the port, such as `http://192.168.1.20:8787`.

The app warns you that the connection is not encrypted. Continue only on a network you trust, and
never open this port to the internet.

`localhost` does not work in the Android app, because on a phone it means the phone itself.

### Use the app

- **Reload** refreshes the page.
- **Server** returns to the address screen, where you can switch servers or open the demo.
- The menu icon at the top left opens the console menu.
- Reports and exports are saved to your **Downloads** folder.
- Links to other websites open in your browser.

If you lose your phone, change your password from another device. That signs out the phone.

## 5. Run your first test

Start with something harmless that you own, such as a test website.

**Add the target's owner and scope (recommended)**

1. Open **Engagements → Assets** and select **Add company**.
2. Enter a name. Under **Asset scope**, list the domains, IP addresses and ranges you may test, one
   per line. Select **Save**.

**Create the task**

1. Open **Engagements → Tasks** and select **New task**.
2. Fill in the form:

   | Field | What to enter |
   | --- | --- |
   | **Name** | A short name you will recognize |
   | **Description** | Background and rules, such as "Staging site. No load testing. Office hours only." |
   | **Goal** | The target and the result you want, such as "Find and document unauthorized access to user records on staging.example.com" |
   | **Linked company asset scope** | The company you added |
   | **Task-level asset intercept / allow rules** | Extra targets to block, or the only ones to allow |
   | **Test accounts** | Logins the agents may use. Never use real customers' accounts. They are sent to your AI provider. |

3. Open **Advanced settings** and check that **Target gate** is on. It is on by default when you link
   a company or add asset rules, and off otherwise.
4. Select **Create**.

**Follow the task.** Select the eye icon next to it. The main tabs are:

| Tab | What it shows |
| --- | --- |
| **Sessions** | What each agent is doing. You can message the main agent here. |
| **Overview** | Goals, progress and task settings |
| **Exploration graph** | How each step led to the next |
| **Findings** | Problems found so far |
| **Asset coverage** | What has and has not been tested |
| **Interception approval** | Actions waiting for your decision |
| **Report** | The written report |

Use **Pause** at the top to stop the work, for example if a target slows down.

![A task's Sessions tab](../screenshots/sessions.png)

## 6. Approve or deny risky actions

The agents stop and ask when an action matches one of your rules or reaches a target that has not been
approved.

1. Open **Guardrails → Approval Records**, or the task's **Interception approval** tab.
2. Expand the request to see the exact command, the target and the reason.
3. Approve it only if the target is in scope and you understand what the command does. Otherwise,
   deny it.

![Approval Records page](../screenshots/intercept.png)

To set your own rules, open **Guardrails → Interception Rules** and select **Create rule**. A rule can
ask first or block outright. Rules with a higher priority number are checked first, and the first
match wins. To forbid particular domains or addresses, use **Guardrails → Asset Interception**.

**Turbo mode** approves most requests without asking you. Leave it off unless you are in an isolated
lab.

## 7. Review findings and reports

AI agents make mistakes. Check every finding yourself before you report it.

1. Open **Engagements → Findings** and expand a finding to read its details and evidence.
2. Set its status, for example to **Confirmed** or **False positive**.
3. Select **Retest** to have the agents check it again, for example after a fix. Select **Deepen** to
   explore it further.
4. Track where the report stands in the **Report** column, such as **Submitted** or **Accepted**.

![Findings page](../screenshots/findings.png)

To share results:

- **One task:** open its **Report** tab and select **Download**. The report is a Markdown file.
- **Several findings:** select **Export** on the **Findings** page.

Reports can contain passwords and personal data. Store and send them securely.

## 8. What each menu item does

| Menu | Item | Use it to |
| --- | --- | --- |
| **Overview** | Dashboard | See activity, findings and model usage at a glance |
| | Chat | Talk to an agent |
| **Engagements** | Tasks | Create and follow tests |
| | Findings | Review results from all tasks |
| | Assets | Manage companies, domains, addresses and services |
| | Asset Sync | Import assets from ScopeSentry |
| | Workspace | Browse files the agents created |
| **Evidence** | Traffic | Inspect recorded web requests and responses |
| | Browser | See the agents' browser |
| | Tool Execution | See the commands that ran |
| | LLM Recording | See what was sent to the AI model |
| **AI & Tools** | LLM | Connect AI models |
| | Agent, Skill, Tools, MCP | Change how agents work and what they can use |
| **Guardrails** | Interception Rules | Decide which actions need approval or are blocked |
| | Asset Interception | Block or allow targets |
| | Approval Records | Decide requests and see past decisions |
| **Administration** | Notifications | Send alerts to other services |
| | Chat bot | Use QUANTIXA from a chat app |
| | Logs | See server messages |
| | System Settings | Traffic recording, request speed, proxies and more |

## 9. Look after the server

### In the Windows app

| To | Do this |
| --- | --- |
| Start it | Open QUANTIXA, or select **Start** on the start page |
| Stop it | Select **QUANTIXA → Stop the server on this PC** |
| Update it | Close QUANTIXA, replace `QUANTIXA.exe` with the newer one and open it. Your data stays. |

The other jobs need a command. Select **QUANTIXA → Open the server's folder**. Right-click an empty
area of the folder and select **Open in Terminal**. On Windows 10, hold **Shift** while you right-click
and select **Open PowerShell window here**.

**See its messages:**

```powershell
docker compose logs artex
```

**Reset a forgotten password.** While the server runs, enter these commands. Then select
**QUANTIXA → Start page** and **Start**. The app opens the page where you choose a new password.

```powershell
docker compose exec postgres psql -U artex -c `
  "UPDATE users SET password_hash = NULL WHERE is_break_glass"
docker compose restart artex
```

**Back it up.** Stop the server first. This command saves everything in the file `quantixa-backup.tgz`
in the server's folder:

```powershell
docker run --rm -v quantixa_pgdata:/b/pgdata -v quantixa_data:/b/data `
  -v quantixa_keys:/b/keys -v quantixa_skills:/b/skills -v "${PWD}:/out" `
  alpine tar czf /out/quantixa-backup.tgz -C /b .
```

Copy the file to another device. It contains your findings, saved passwords and keys, so keep it where
only you can open it.

**Restore it on another PC.** Install Docker Desktop and open QUANTIXA there, but do not select
**Start** yet. Copy the backup to the server's folder, run this command there, then select **Start**:

```powershell
docker run --rm -v quantixa_pgdata:/b/pgdata -v quantixa_data:/b/data `
  -v quantixa_keys:/b/keys -v quantixa_skills:/b/skills -v "${PWD}:/out" `
  alpine tar xzf /out/quantixa-backup.tgz -C /b
```

**Remove it.** If you use Docker Desktop only for QUANTIXA, uninstall Docker Desktop. This
[deletes the server and all its data](https://docs.docker.com/desktop/uninstall/). If you also use it
for other things:

1. In Docker Desktop, delete everything whose name starts with `quantixa` or `artex`, first under
   **Containers**, then under **Volumes** and **Images**. Also delete the image `postgres` if nothing
   else uses it.
2. Delete the leftovers of the build, which take several gigabytes:

   ```powershell
   docker builder prune --all
   ```

In both cases, delete `QUANTIXA.exe` and the folder `%LOCALAPPDATA%\QUANTIXA` at the end.

### On any other server

Run these commands in the `artex` folder on the server.

| To | Run |
| --- | --- |
| Check that it is running | `docker compose ps` |
| See its messages | `docker compose logs artex` |
| Stop it | `docker compose down` |
| Start it | `docker compose up -d` |
| Update it | `./update.sh` |
| Back it up | `scripts/backup.sh --with-data` |
| Reset a forgotten password | `./reset-password.sh -m docker`, then `docker compose restart artex` |

Do not add `-v` to `docker compose down`. It deletes your data.

**Back up the `keys` folder as well**, and keep it apart from the other backups. Without it, saved API
keys and other secrets cannot be recovered. With Docker Desktop, `keys` and `data` are Docker volumes:
see [Backups](../README.md#backups).

## 10. Fix common problems

| Problem | What to do |
| --- | --- |
| **Sign in** is greyed out | Tick **I have read and agree to Terms of Use**. |
| Sign-in is refused after several tries | Wait 15 minutes. The server limits repeated attempts. |
| Windows says that it protected your PC | Select **More info**, then **Run anyway**. |
| Windows says that Smart App Control blocked the app | It [allows no exceptions](https://support.microsoft.com/windows/smart-app-control-faq-285ea03d-fa88-4d56-882e-6698afdb7003) for apps without a trusted signature. Have your company sign `QUANTIXA.exe`, or turn Smart App Control off in **Windows Security → App & browser control**. |
| Docker Desktop says that virtualization is off | [Turn it on](https://docs.docker.com/desktop/troubleshoot-and-support/troubleshoot/topics/#virtualization-must-be-turned-on) in the BIOS or UEFI settings of the PC. |
| The Windows app says that a part could not be built | Check your internet connection and disk space, then select **Try again**. If the last lines under **Show details** complain about a certificate, your network inspects encrypted traffic. This stops the build, and can later stop the AI model. Ask your IT department to exempt this PC, or use another network. |
| The Windows app says that your network has reached Docker's download limit | [The limit](https://docs.docker.com/docker-hub/usage/pulls/) applies to the whole network, and your colleagues' downloads count too. Sign in to Docker Desktop with a free account, or wait a few hours. Then select **Try again**. |
| The Windows app says that the server did not start | Select **Show details**. If the last lines say that port 8787 or 8788 is in use, close the other program that uses it. Otherwise, restart Docker Desktop. Then select **Try again**. |
| The app says it could not reach the server | Open the same address in the phone's browser. If that fails too, check the address, the Wi-Fi or VPN, `ARTEX_BIND_ADDR` and the server's firewall. If the server is a Windows PC, set its network to **Private** in the Windows settings, and allow Docker Desktop in the Windows firewall. |
| The app says the certificate is not trusted | Use a valid certificate, or install your company's CA certificate on the phone. |
| The app shows a blank page | Update **Android System WebView** and **Chrome** in the Play Store, then tap **Reload**. |
| The app says Android stopped the page | Close other apps, then connect again. |
| Android will not install an app update | It must be signed with the same key as the installed app. Otherwise, uninstall the old one first. |
| The server restarts again and again with `self-test failed` | On Docker Desktop, follow [these steps](../INSTALL.md#docker-desktop-on-windows-and-macos). |
| The first task fails with `No such image` | Run `docker compose --profile build-only build artex-worker artex-egress-proxy`. |
| A task does nothing | Check that a model is active under **LLM** and passes **Test connection**, and look for requests waiting for approval. |

## License

QUANTIXA is a modified version of ARTEX and uses the same license, AGPL-3.0. If you let other people
use your server over a network, you must offer them its source code, including your changes. The sign-in
page links to it. See [NOTICE.md](../NOTICE.md).
