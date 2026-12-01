"""Legacy backward-compatibility shim. Delegates to kykloi.cli.main."""

from kykloi.cli.main import main

if __name__ == "__main__":
    main()
