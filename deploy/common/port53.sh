# Funções para liberar (e devolver) a porta 53. Não é executado sozinho: é lido
# com ". port53.sh" pelo install.sh/uninstall.sh do tarball e pelos scripts do
# .deb. Só sh POSIX (roda em dash).
#
# No Armbian/Debian recente o systemd-resolved escuta em 127.0.0.53:53 (o
# "stub"), e o tvbox-blocker, que escuta em 0.0.0.0:53, não sobe. A correção é a
# mesma do Pi-hole e do AdGuard Home: desligar só o stub e apontar o
# /etc/resolv.conf para os servidores reais.
#
# O próprio box passa a resolver primeiro por 1.1.1.1 e 9.9.9.9. Sem isso,
# quando o roteador entrega o IP do box como DNS, o box pergunta a si mesmo, e
# no boot as listas são baixadas antes de o DNS do tvbox-blocker subir.
#
# Desfazer à mão:
#   rm /etc/systemd/resolved.conf.d/tvbox-blocker.conf
#   systemctl restart systemd-resolved
#   ln -sf /run/systemd/resolve/stub-resolv.conf /etc/resolv.conf

TVB_RESOLVED_DROPIN=/etc/systemd/resolved.conf.d/tvbox-blocker.conf

# Quem escuta na porta 53 (TCP ou UDP), sem contar o próprio tvbox-blocker.
tvb_port53_users() {
  ss -Hlntup 'sport = :53' 2>/dev/null | grep -v '"tvbox-blocker"' || true
}

# Escreve o drop-in do systemd-resolved, o reinicia e aponta o resolv.conf.
tvb_apply_dropin() {
  install -d /etc/systemd/resolved.conf.d
  cat >"$TVB_RESOLVED_DROPIN" <<'EOF'
# Criado pelo instalador do tvbox-blocker. Libera a porta 53 e faz o próprio box
# resolver por servidores externos (não depende do tvbox-blocker no boot).
# Para desfazer: apague este arquivo, rode "systemctl restart systemd-resolved" e
# "ln -sf /run/systemd/resolve/stub-resolv.conf /etc/resolv.conf".
[Resolve]
DNSStubListener=no
DNS=1.1.1.1 9.9.9.9
EOF
  systemctl restart systemd-resolved
  ln -sf /run/systemd/resolve/resolv.conf /etc/resolv.conf
}

# Retorna 0 se a porta 53 ficou livre para o tvbox-blocker; 1 se outro
# programa a ocupa (e explica qual).
tvb_free_port53() {
  # Drop-in de uma versão anterior (sem DNS=): atualiza, senão o box passa a
  # depender de si mesmo quando o roteador o entregar como DNS. Um DNS= editado
  # à mão é respeitado.
  if [ -f "$TVB_RESOLVED_DROPIN" ] && ! grep -q '^DNS=' "$TVB_RESOLVED_DROPIN"; then
    echo "porta 53: atualizando $TVB_RESOLVED_DROPIN (o box passa a resolver por 1.1.1.1 e 9.9.9.9)"
    tvb_apply_dropin
  fi

  if ! command -v ss >/dev/null 2>&1; then
    echo "aviso: 'ss' não encontrado; não deu para checar a porta 53" >&2
    return 0
  fi
  busy=$(tvb_port53_users)
  [ -z "$busy" ] && return 0

  if echo "$busy" | grep -q 'systemd-resolve' && [ -e /run/systemd/resolve/resolv.conf ]; then
    echo "porta 53: desligando o stub do systemd-resolved (o box continua resolvendo nomes)"
    tvb_apply_dropin
    busy=$(tvb_port53_users)
    [ -z "$busy" ] && return 0
  fi

  echo "ERRO: outro programa já usa a porta 53:" >&2
  echo "$busy" >&2
  echo "Pare-o (por exemplo dnsmasq, pihole-FTL ou AdGuardHome) e rode de novo." >&2
  return 1
}

# Desfaz o tvb_free_port53, se foi ele que mexeu.
tvb_restore_port53() {
  [ -f "$TVB_RESOLVED_DROPIN" ] || return 0
  echo "porta 53: religando o stub do systemd-resolved"
  rm -f "$TVB_RESOLVED_DROPIN"
  systemctl restart systemd-resolved 2>/dev/null || true
  if [ -e /run/systemd/resolve/stub-resolv.conf ]; then
    ln -sf /run/systemd/resolve/stub-resolv.conf /etc/resolv.conf
  fi
}
