"""Legacy backward-compatibility shim. Delegates to kykloi.cli.main."""

import sys
from typing import Optional

from kykloi.cli.main import main as cli_main


def main(argv: Optional[list[str]] = None) -> None:
    args = sys.argv[1:] if argv is None else argv
    cli_main(["build", *args])


if __name__ == "__main__":
    main()
