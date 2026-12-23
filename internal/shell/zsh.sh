autoload -Uz add-zsh-hook
zmodload zsh/datetime

_hxlog_preexec() {
  _hxlog_cmd="$1"
  _hxlog_start=$EPOCHREALTIME
}

_hxlog_precmd() {
  local exit_code=$?
  [[ -z "$_hxlog_cmd" ]] && return
  [[ "$_hxlog_cmd" == hxlog* ]] && { unset _hxlog_cmd _hxlog_start; return }
  hxlog add \
    --cmd "$_hxlog_cmd" \
    --cwd "$PWD" \
    --exit "$exit_code" \
    --start "$_hxlog_start" \
    --end "$EPOCHREALTIME"
  unset _hxlog_cmd _hxlog_start
}

add-zsh-hook preexec _hxlog_preexec
add-zsh-hook precmd _hxlog_precmd