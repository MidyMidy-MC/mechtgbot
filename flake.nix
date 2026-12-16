{
  nixConfig = rec {
    experimental-features = [
      "nix-command"
      "flakes"
    ];

    substituters = [
      # Replace official cache with a mirror located in China
      #
      # Feel free to remove this line if you are not in China
      "https://mirrors.ustc.edu.cn/nix-channels/store"
      "https://mirrors.ustc.edu.cn/nix-channels/store" # 中科大
      "https://mirrors.tuna.tsinghua.edu.cn/nix-channels/store" # 清华
      "https://mirrors.bfsu.edu.cn/nix-channels/store" # 北外
      "https://mirror.sjtu.edu.cn/nix-channels/store" # 交大
      #"https://cache.nixos.org"
    ];
    trusted-substituters = substituters;
    trusted-users = [
      "coder"
    ];
  };

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    utils.url = "github:numtide/flake-utils";
    treefmt-nix.url = "github:numtide/treefmt-nix";
  };

  outputs =
    {
      nixpkgs,
      utils,
      treefmt-nix,
      ...
    }:
    utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs { inherit system; };
        treefmtEval = treefmt-nix.lib.evalModule pkgs ./treefmt.nix;
      in
      {
        formatter = treefmtEval.config.build.wrapper;
        defaultPackage = pkgs.buildGoModule {
          pname = "mech-tg-bot";
          version = "0.1.0";
          src = ./.;
          vendorHash = "sha256-KbAqVEFReKWF8e+bPHaifBNPmsbbykXjL2lWMEzPHBg=";
          meta = {
            description = "a notify bot for game MECH";
            homepage = "https://github.com/MidyMidy-MC/mechtgbot";
          };
        };

        devShell =
          with pkgs;
          mkShell {
            buildInputs = [
              go
              gopls
            ];
          };
      }
    );
}
