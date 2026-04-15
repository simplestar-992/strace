#!/bin/bash
# Strace - System call tracer
# Trace system calls and signals

CMD="$2"
ARGS="${@:3}"

usage() {
    cat << 'EOF'
Strace - System Call Tracer
Usage: strace <command> [args...]

Examples:
  strace ls -la
  strace -e open,read cat file.txt
  strace -p 1234           # Attach to PID
  strace -f -e trace=network curl http://example.com
  strace -s 200 curl http://example.com  # Show strings
EOF
}

if [ "$1" = "-h" ] || [ -z "$CMD" ]; then
    usage
    exit 0
fi

command -v strace &>/dev/null || {
    echo "Installing strace..."
    apt-get install -y strace 2>/dev/null
}

if [ "$1" = "-p" ]; then
    strace -p "$CMD" "$@"
elif [ "$(id -u)" -ne 0 ]; then
    sudo strace "$@"
else
    strace -ff -tt -T "$CMD" $ARGS 2>&1 | head -100
fi
