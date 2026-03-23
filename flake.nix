{
  description = "Quotes";
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.05";
  };
  outputs = { self, nixpkgs, ... } @ inputs: let
    pkgs = import nixpkgs {
      system = "x86_64-linux";
      config = {
        allowUnfree = true;
      };
    };
  in {
    devShell.x86_64-linux = pkgs.mkShell {
      packages = with pkgs; [
        vtsls
        caddy
        go
        gopls
        nodejs
        pnpm
        sqlite
      ];

      shellHook = ''
        export CGO_ENABLED=0
      '';
    };
  };
}
