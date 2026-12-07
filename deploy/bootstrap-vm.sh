#!/usr/bin/env bash
# One-time bootstrap script for an OCI AMD E2.1.Micro VM (Ubuntu 22.04/24.04 or Oracle Linux 8/9).
# Run as root: sudo bash deploy/bootstrap-vm.sh
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then
  echo "Please run as root (sudo bash $0)" >&2
  exit 1
fi

echo "==> 1. Creating biassio system user and directories"
if ! id -u biassio >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin biassio
fi
mkdir -p /opt/biassio/releases /var/lib/biassio/data
chown -R biassio:biassio /opt/biassio /var/lib/biassio

echo "==> 2. Adding 1 GB swapfile (safety net for 1 GB Micro VM)"
if [ ! -f /swapfile ]; then
  fallocate -l 1G /swapfile || dd if=/dev/zero of=/swapfile bs=1M count=1024
  chmod 600 /swapfile
  mkswap /swapfile
  swapon /swapfile
  echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi

echo "==> 3. Installing Caddy and opening ports 80/443"
if command -v apt-get >/dev/null 2>&1; then
  apt-get update -y
  apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl gnupg
  curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
  curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null
  apt-get update -y
  apt-get install -y caddy

  # OCI Ubuntu images use iptables rules that block 80/443 by default.
  iptables -I INPUT 6 -m state --state NEW -p tcp --dport 80 -j ACCEPT || true
  iptables -I INPUT 6 -m state --state NEW -p tcp --dport 443 -j ACCEPT || true
  if command -v netfilter-persistent >/dev/null 2>&1; then
    netfilter-persistent save
  fi
elif command -v dnf >/dev/null 2>&1; then
  dnf install -y 'dnf-command(copr)' curl
  dnf copr enable -y @caddy/caddy
  dnf install -y caddy

  if systemctl is-active --quiet firewalld; then
    firewall-cmd --permanent --add-service=http
    firewall-cmd --permanent --add-service=https
    firewall-cmd --reload
  fi
else
  echo "Unsupported package manager. Install Caddy and open ports 80/443 manually." >&2
fi

systemctl enable --now caddy

echo "==> 4. Checking Oracle Cloud Agent (required for OCI DevOps Instance Group deploys)"
if systemctl list-unit-files | grep -q oracle-cloud-agent; then
  systemctl status oracle-cloud-agent --no-pager || true
else
  echo "WARNING: oracle-cloud-agent service not found. Ensure the 'Compute Instance Run Command' plugin is enabled in OCI Console."
fi

echo "==> Bootstrap complete!"
echo "Next: ensure OCI VCN Security List allows inbound TCP 80 and 443, point DNS A record for biassio.com to this VM's public IP, and trigger your OCI DevOps pipeline."
