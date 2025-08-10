{
  virtualisation.podman.enable = true;
  virtualisation.oci-containers.backend = "podman";

  # Just ensure the state/config dir exists; you manage the YAML out-of-band.
  systemd.tmpfiles.rules = [
    "d /var/lib/nixgitops 0750 root root -"
  ];

  virtualisation.oci-containers.containers.nixgitopsd = {
    # 2) Pin by digest (example digest shown; replace with your own)
    image = "registry/hanapedia/nixos-gitops@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa";

    autoStart = true;

    extraOptions = [
      # 2) Don’t attempt pulls at start; we’re pinned to a digest.
      "--pull=never"
      # Host access for nixos-rebuild to affect the host
      "--network=host"
      "--pid=host"
      "--privileged"
      # optional healthcheck (still fine with digest)
      "--health-cmd=curl -fsS http://127.0.0.1:8080/healthz || exit 1"
      "--health-interval=30s"
      "--health-retries=3"
    ];

    volumes = [
      # 1) Mount your out-of-band config file into the container
      "/var/lib/nixgitops/config.yaml:/etc/nixgitops/config.yaml:ro"
      # agent state + repo workdir
      "/var/lib/nixgitops:/var/lib/nixgitops"
      # host nix + systemd so the agent can switch generations
      "/nix:/nix"
      "/run/current-system:/run/current-system:ro"
      "/run/systemd:/run/systemd"
    ];

    environment = {
      PATH = "/run/current-system/sw/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin";
    };

    cmd = [ "daemon" "--config" "/etc/nixgitops/config.yaml" ];

    # With digest pinning and --pull=never, auto-update is typically disabled.
    # (Omit the autoupdate label.)
    # labels = { };
  };

  # Make the generated systemd unit resilient; rebuilds never block.
  systemd.services."podman-nixgitopsd".serviceConfig = {
    Restart = "on-failure";
    RestartSec = 5;
    StartLimitIntervalSec = 0;
    TimeoutStartSec = 0;
  };
}
