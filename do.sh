

#!/bin/sh

do_build() {
	docker build -t dvob/hati .
}

if ! type do_"$1" >/dev/null 2>&1; then
        echo "task '$1' does not exist" >&2
        exit 1
fi

cmd=$1
shift
do_$cmd "$@"
