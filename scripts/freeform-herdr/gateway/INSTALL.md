# Connect Herdr for Freeform

This trial lets a person with Coder SSH access enroll a phone in a running Herdr Core workspace. The phone needs a reachable SSH address and a way to present a public key. The official app's precise handshake still needs a real device test. Try this first on a test deployment with disposable workspaces.

## What each person does

1. Enable **Herdr Core** when creating or editing the workspace. Start the workspace. Click **Connect Herdr** in Coder. A teammate with SSH access can follow the same button link and use their own Coder login.
2. Sign in with Coder. Confirm the displayed workspace owner, name and your username. Keep this page open. The empty address reservation lasts five minutes.
3. In [Herdr Mobile](https://herdr.dev/mobile/), add a machine. Copy **Address**, **User** and **Port** from the setup page. Compare the SSH host fingerprint when prompted. Cancel if it differs. The first attempt may be refused until the phone is enrolled.
4. Copy only the phone's SSH **public** key into the page and select **Authorize**. The portal accepts one Ed25519, RSA or ECDSA P-256 OpenSSH public key. Never paste a private key, password or Coder token. If the app cannot provide a public key, stop and check the app's supported authentication methods.
5. Connect again. Check that the expected Core session is visible. Each person signs in independently. Return through the same button to disconnect and remove a device.

The web session lasts up to ten minutes. Device grants last up to one hour or the shorter OAuth expiry. Use the current port shown each time you enroll. Removing a device cuts its connection. Stopping or rebuilding the workspace, restarting the gateway or losing access ends the grant. Running commands and data already written in the workspace may remain.

## Security and trust

The gateway is a trusted server. It terminates SSH and carries terminal data. An enrolled device can run commands and access files, credentials and other people's Core sessions as the workspace OS user. Separate logins let people revoke their own devices. Use separate workspaces when users require isolation. Limit this trial to trusted participants and protect the gateway as carefully as a workspace administrator's computer.

The portal asks Coder for `user:read workspace:read workspace:ssh`. **The OAuth scopes can cover other workspaces available to the person.** The gateway restricts a device to one workspace UUID and build agent. This is an application restriction. The earlier single-workspace CLI test additionally used Coder's token allow list. Do not treat these two permission models as equivalent. Use a dedicated account with access only to the intended workspaces when a Coder-enforced boundary is required.

OAuth uses a confidential client and PKCE. Tokens stay in memory and are never sent to a phone or workspace. The gateway does not refresh them. It checks SSH permission, refuses workspace update permission and rechecks access every 15 seconds with an eight-second timeout. Coder failures end grants. Users can revoke the OAuth authorization in Coder. An administrator can terminate all sessions with `sudo systemctl stop freeform-herdr`.

## One-time administrator setup

Use a dedicated Linux x86-64 systemd host with systemd 247 or newer, Bash, curl, coreutils, trusted CA certificates, working time synchronization, and access to Coder and its network relays. Choose a single trusted Freeform template. The installer never edits DNS, the firewall, reverse proxy, Coder settings or template versions.

1. Reserve an HTTPS origin such as `https://connect.example.org` and a separate wildcard DNS record such as `*.ssh.example.org` pointing at the gateway's IPv4 address. Use DNS-only records for SSH. Each workspace gets a distinct name and a host key derived from its UUID and the gateway seed. SSH sends no hostname, so the destination TCP port selects the workspace. Reserve one unprivileged TCP port per simultaneous workspace from a dedicated range of up to 256 ports. Keep it separate from other services. Restrict ingress to trusted networks wherever possible. Keep the Coder agent, Core socket and port 9781 private.
2. Configure an HTTPS reverse proxy on the same server for the portal. Preserve Host and Origin and disable logging of query strings, cookies, bodies and OAuth codes. Limit requests to login and callback routes. A minimal Caddy site with access logging off is shown below. Use a dedicated host without untrusted local users.

   ```caddyfile
   connect.example.org {
       reverse_proxy 127.0.0.1:9781
   }
   ```

3. Enable the [Coder OAuth2 provider](https://coder.com/docs/admin/integrations/oauth2-provider) on the control plane. Set `CODER_OAUTH2_PROVIDER_ENABLE=true` in the deployment configuration and apply through your normal deployment process. Confirm the Coder origin serves `/.well-known/oauth-authorization-server`.
4. Register a confidential application with the exact HTTPS portal origin plus `/callback`. Use the allowed scopes `user:read workspace:read workspace:ssh` only. Generate an application secret and keep it in the operator's secret store. Find the UUID of the Freeform **template**, distinct from a version or workspace UUID.
5. Transfer the verified installer archive to the server and extract it into a private directory. Review the script, verify the archive checksum through a trusted channel, and run the following commands there. Enter the client secret only at the hidden prompt.

   ```bash
   sha256sum --check SHA256SUMS
   sudo bash install.sh
   sudo systemctl status freeform-herdr
   ```

6. Set the Freeform template's administrator variable `herdr_portal_url` to the HTTPS origin without a trailing slash. Use the accompanying Freeform candidate or build it from the integration checkout. Keep the default empty on other deployments. Test an inactive version in a fresh workspace first. Only a running workspace with Core enabled and this URL configured gets the external button. The gateway checks the template ID, workspace ID and the matching app URL before issuing a grant.
7. Test two users, an unshared workspace, wrong keys, revocation and a rebuild. Verify access on mobile data with the Mac offline. Validate the app's SSH requests before expanding the allow list. Check `journalctl -u freeform-herdr` for connection events without collecting session contents.

## Recovery and removal

The service runs with a dynamic Unix user. Root-owned configuration, host seed and application secret live under `/etc/freeform-herdr`. Preserve the seed privately across upgrades to retain host fingerprints. Never reuse a compromised seed. Re-verify host fingerprints out of band after rotation. Port assignments and device grants are memory-only. A restart requires re-enrollment.

To retire this trial, stop and disable the service with `sudo systemctl disable --now freeform-herdr`, remove the portal URL from the template on its next reviewed build, revoke application access in Coder and remove the gateway's firewall, proxy and DNS entries. Review retained configuration before deleting anything.
