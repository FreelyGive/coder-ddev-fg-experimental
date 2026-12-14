#!/usr/bin/env bash
# Run on a Linux systemd host. Never send a Coder account token here.
set -euo pipefail
umask 077
cd "$(dirname "$0")"
[[ $(id -u) == 0 && $(uname -m) == x86_64 && -d /run/systemd/system ]] || {
    echo "Use sudo on the Linux x86-64 systemd gateway host." >&2
    exit 1
}
sha256sum --check SHA256SUMS
conf=/etc/freeform-herdr
unit=/etc/systemd/system/freeform-herdr.service
bin=/usr/local/libexec/freeform-herdr
if [[ -e $conf || -e $unit || -e $bin ]]; then
    echo "Existing installation detected. Review it before upgrading. Preserve the host seed." >&2
    exit 1
fi
read -rp 'Coder HTTPS origin, no trailing slash > ' coder
read -rp 'Connect Herdr HTTPS origin, no trailing slash > ' portal
read -rp 'Wildcard SSH DNS suffix, without *. > ' domain
read -rp 'Freeform template UUID > ' template
read -rp 'First and last approved SSH port, separated by a space > ' first last
for origin in "$coder" "$portal"; do
    [[ $origin =~ ^https://[a-zA-Z0-9.-]+(:[0-9]+)?$ ]] || { echo "Invalid HTTPS origin."; exit 1; }
done
[[ $domain =~ ^([a-z0-9][a-z0-9-]*\.)+[a-z]{2,}$ ]] || { echo "Invalid SSH domain."; exit 1; }
[[ $template =~ ^[0-9a-fA-F]{8}-([0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}$ ]] || { echo "Invalid template UUID."; exit 1; }
[[ $first =~ ^[1-9][0-9]{3,4}$ && $last =~ ^[1-9][0-9]{3,4}$ ]] || { echo "Use decimal port numbers."; exit 1; }
((first>=1024 && last<=65535 && last>=first && last-first<256)) || { echo "Invalid port range."; exit 1; }
curl --silent --show-error --fail --max-time 10 "$coder/.well-known/oauth-authorization-server" |
    grep -F 'oauth2/authorize' >/dev/null || { echo 'Check Coder OAuth2 provider availability before installing.'; exit 1; }
echo "Register an OAuth2 application with redirect URI $portal/callback"
echo "Allow only user:read workspace:read workspace:ssh"
read -rp 'Application client ID > ' client
[[ $client =~ ^[a-zA-Z0-9_-]+$ ]] || { echo "Invalid client ID."; exit 1; }
read -rsp 'OAuth client secret (hidden) > ' secret
echo
[[ -n $secret ]] || exit 1
install -d -m 0700 "$conf"
install -D -m 0755 herdr-gateway-linux-amd64 "$bin"
install -m 0644 freeform-herdr.service "$unit"
head -c 32 /dev/urandom > "$conf/host-seed"
printf '%s' "$secret" > "$conf/oauth-secret"
unset secret
cat > "$conf/config" <<EOF
HERDR_CODER_URL=$coder
HERDR_PORTAL_URL=$portal
HERDR_SSH_DOMAIN=$domain
HERDR_TEMPLATE_ID=$template
HERDR_CLIENT_ID=$client
HERDR_PORT_FIRST=$first
HERDR_PORT_LAST=$last
EOF
systemctl daemon-reload
systemctl enable --now freeform-herdr.service
systemctl is-active --quiet freeform-herdr.service
echo "Proxy $portal to 127.0.0.1:9781 over the local interface. Preserve Host. Disable URL logging."
echo "Verify wildcard DNS for *.$domain and the approved TCP range $first to $last."
echo "Set herdr_portal_url to $portal in the Freeform template configuration."
echo "No DNS, firewall or Coder deployment settings were changed."
