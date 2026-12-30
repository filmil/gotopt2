#!/bin/bash -x
/bin/bash
set -euo pipefail

GOTOPT2="$1"
GENERATOR="$2"

TEMP_DIR="test_tmp_$$"
mkdir -p "$TEMP_DIR"
trap "rm -rf '$TEMP_DIR'" EXIT

run_test() {
  local name="$1"
  local config_content="$2"
  shift 2
  local args=("$@")

  echo "Testing: $name"

  local config_file="$TEMP_DIR/config_$name.yaml"
  echo "$config_content" > "$config_file"

  local out_gotopt2="$TEMP_DIR/out_gotopt2_$name"
  local err_gotopt2="$TEMP_DIR/err_gotopt2_$name"
  local out_generator="$TEMP_DIR/out_generator_$name"
  local err_generator="$TEMP_DIR/err_generator_$name"
  local parser_sh="$TEMP_DIR/parser_$name.sh"

  set +e
  "$GOTOPT2" "${args[@]}" < "$config_file" > "$out_gotopt2" 2> "$err_gotopt2"
  local gotopt2_exit=$?

  "$GENERATOR" < "$config_file" > "$parser_sh" 
  bash -c "source $parser_sh; parse_args \"\$@\"" _ "${args[@]}" > "$out_generator" 2> "$err_generator"
  local generator_exit=$?
  set -e

  if [[ $gotopt2_exit -ne $generator_exit ]]; then
      echo "Exit codes differ for test $name: gotopt2=$gotopt2_exit, generator=$generator_exit"
      exit 1
  fi

  if [[ "$name" == "MissingRequired" ]]; then
      [[ $gotopt2_exit -eq 142 ]]
      grep -q "missing required flag --count" "$err_gotopt2"
      grep -q "missing required flag --count" "$err_generator"
      return
  fi

  if [[ "$name" == "Help" || "$name" == "CustomUsage" ]]; then
      # Help output to stderr might be slightly different stylistically, 
      # but we can check if both exited 11 and printed something.
      if [[ $gotopt2_exit -ne 11 ]]; then
         echo "gotopt2 didn't exit with 11 on help!"
         exit 1
      fi
      if [[ "$name" == "CustomUsage" ]]; then
          if ! grep -q "My custom usage" "$err_generator"; then
             echo "generator didn't print custom usage!"
             exit 1
          fi
          if ! grep -q "My custom usage" "$err_gotopt2"; then
             echo "gotopt2 didn't print custom usage!"
             exit 1
          fi
      else
          if ! grep -q "Usage" "$err_generator"; then
             echo "generator didn't print usage!"
             exit 1
          fi
      fi
  else
      local env_gotopt2="$TEMP_DIR/env_gotopt2_$name"
      local env_generator="$TEMP_DIR/env_generator_$name"

      # We ignore standard output from the generator, but we extract env vars
      bash -c "source \"$out_gotopt2\"; declare -p | grep -E '(gotopt2_|my_prefix)' | grep -v BASH_EXECUTION_STRING | grep -v '_=' | sort" > "$env_gotopt2"
      bash -c "source \"$parser_sh\"; parse_args \"\$@\"; declare -p | grep -E '(gotopt2_|my_prefix)' | grep -v BASH_EXECUTION_STRING | grep -v '_=' | sort" _ "${args[@]}" > "$env_generator"

      if ! diff -u "$env_gotopt2" "$env_generator"; then
        echo "Environment variables differ for test: $name"
        exit 1
      fi
  fi

  if command -v fish >/dev/null 2>&1; then
      local err_generator_fish="$TEMP_DIR/err_generator_fish_$name"
      local parser_fish="$TEMP_DIR/parser_$name.fish"

      "$GENERATOR" --shell=fish < "$config_file" > "$parser_fish" 

      set +e
      # Run it once just to get exit code and stderr
      fish -c "source $parser_fish; parse_args \$argv" -- "${args[@]}" > /dev/null 2> "$err_generator_fish"
      local generator_fish_exit=$?
      set -e

      # Help returns 11 in both generators. If gotopt2_exit=0, we expect 0.
      if [[ $gotopt2_exit -ne $generator_fish_exit ]]; then
          echo "Exit codes differ for fish test $name: gotopt2=$gotopt2_exit, generator=$generator_fish_exit"
          cat "$err_generator_fish"
          exit 1
      fi

      if [[ "$name" != "Help" && "$name" != "CustomUsage" ]]; then
          local env_gotopt2_fish="$TEMP_DIR/env_gotopt2_fish_$name"
          local env_generator_fish="$TEMP_DIR/env_generator_fish_$name"

          # We parse out the variable names only to ensure they both exported the correct variables.
          # The bash generated file has $VAR='VAL' and we convert this list of keys to compare against fish.
          bash -c "cat $out_gotopt2 | grep -E '^(gotopt2_|my_prefix)' | cut -d'=' -f1 | sort" > "$env_gotopt2_fish"
          fish -c "source $parser_fish; parse_args \$argv; set | grep -E '^(gotopt2_|my_prefix)' | string split ' ' -f1 | sort" -- "${args[@]}" > "$env_generator_fish"

          # We also want to filter out 'args__' if it's empty, because bash outputs nothing for it,
          # but fish's `set` will still list the variable key with empty contents.
          sed -i '/args__/d' "$env_gotopt2_fish"
          sed -i '/args__/d' "$env_generator_fish"

          if ! diff -u "$env_gotopt2_fish" "$env_generator_fish"; then
              echo "Fish environment variables differ for test: $name"
              exit 1
          fi
      fi
  fi
}

CONFIG_1='
flags:
- name: "foo"
  help: "This is foo"
  type: string
- name: "bool-flag"
  type: bool
- name: "list-flag"
  type: stringlist
'
run_test "Basic" "$CONFIG_1" "--foo=bar" "--bool-flag" "pos1" "pos2"

CONFIG_2='
ALL_CAPS: true
prefix: "my_prefix_"
flags:
- name: "foo-bar"
  help: "This is foo"
  type: string
'
run_test "PrefixAndCaps" "$CONFIG_2" "--foo-bar=baz" "arg1"

CONFIG_3='
flags:
- name: "foo"
  type: string
  help: "Foo configuration"
'
run_test "Help" "$CONFIG_3" "--help"

CONFIG_4='
trueValue: "on"
flags:
- name: "mybool"
  type: bool
'
run_test "TrueValue" "$CONFIG_4" "--mybool"

CONFIG_7='
usage: "My custom usage"
flags:
- name: "foo"
  type: string
  help: "Foo configuration"
'
run_test "CustomUsage" "$CONFIG_7" "--help"

REQUIRED_CONFIG='
flags:
- name: "count"
  type: int
  required: true
  default: 3
'
run_test "MissingRequired" "$REQUIRED_CONFIG" "--"
run_test "RequiredZero" "$REQUIRED_CONFIG" "--count=0"


ENV_CONFIG='
flags:
- name: "db-password"
  type: string
  default: "guest"
  env: TEST_COMPARE_DB_PASS
- name: "port"
  type: int
  default: 8080
  env: TEST_COMPARE_PORT
- name: "debug"
  type: bool
  default: false
  env: TEST_COMPARE_DEBUG
- name: "items"
  type: stringlist
  env: TEST_COMPARE_ITEMS
- name: "api-key"
  type: string
  required: true
  env: TEST_COMPARE_API_KEY
'
TEST_COMPARE_DB_PASS="s3cret" TEST_COMPARE_PORT="9090" TEST_COMPARE_DEBUG="true" TEST_COMPARE_ITEMS="a,b" TEST_COMPARE_API_KEY="k1" \
  run_test "EnvFallback" "$ENV_CONFIG"
TEST_COMPARE_DB_PASS="s3cret" TEST_COMPARE_PORT="9090" TEST_COMPARE_DEBUG="false" TEST_COMPARE_ITEMS="a,b" TEST_COMPARE_API_KEY="k1" \
  run_test "EnvOverrideByCLI" "$ENV_CONFIG" "--db-password=cli" "--port=3000" "--debug" "--items=x,y"
TEST_COMPARE_DB_PASS="" TEST_COMPARE_PORT="" TEST_COMPARE_DEBUG="" TEST_COMPARE_ITEMS="" TEST_COMPARE_API_KEY="k1" \
  run_test "EnvEmptyFallback" "$ENV_CONFIG"

LIST_CONFIG='
flags:
- name: "items"
  type: stringlist
  env: TEST_COMPARE_LIST
- name: "other"
  type: stringlist
'
unset TEST_COMPARE_LIST

# Check exact values in addition to consistency between the parsers.
run_stringlist_test() {
  local name="$1"
  local check_fish="$2"
  local expected="$3"
  shift 3

  run_test "$name" "$LIST_CONFIG" "$@"

  local want="$TEMP_DIR/want_$name"
  local actual_gotopt2="$TEMP_DIR/actual_gotopt2_$name"
  local actual_generator="$TEMP_DIR/actual_generator_$name"
  printf '%s\n' "gotopt2_items__list=$expected" > "$TEMP_DIR/expected_$name"
  bash -c 'source "$1"; for item in "${gotopt2_items__list[@]}"; do printf "<%s>\0" "$item"; done' _ "$TEMP_DIR/expected_$name" > "$want"
  bash -c 'source "$1"; for item in "${gotopt2_items__list[@]}"; do printf "<%s>\0" "$item"; done' _ "$TEMP_DIR/out_gotopt2_$name" > "$actual_gotopt2"
  bash -c 'generator="$1"; shift; source "$generator"; parse_args "$@"; for item in "${gotopt2_items__list[@]}"; do printf "<%s>\0" "$item"; done' _ "$TEMP_DIR/parser_$name.sh" "$@" > "$actual_generator"
  if ! diff -u "$want" "$actual_gotopt2" || ! diff -u "$want" "$actual_generator"; then
    echo "Unexpected stringlist output for test: $name"
    exit 1
  fi

  if [[ "$check_fish" == fish ]] && command -v fish >/dev/null 2>&1; then
    local actual_fish="$TEMP_DIR/actual_fish_$name"
    fish -c 'source $argv[1]; set -e argv[1]; parse_args $argv
for item in $gotopt2_items__list
  printf "<%s>" "$item"
  printf "\x00"
end' -- "$TEMP_DIR/parser_$name.fish" "$@" > "$actual_fish"
    if ! diff -u "$want" "$actual_fish"; then
      echo "Unexpected fish stringlist output for test: $name"
      exit 1
    fi
  fi
}

run_stringlist_test "StringListBasic" fish "('a' 'b' 'c')" "--items=a,b,c"
run_stringlist_test "StringListEmpty" fish "()" "--items="
run_stringlist_test "StringListTrailingComma" fish "('a' 'b' '')" "--items=a,b,"
run_stringlist_test "StringListCommaOnly" fish "('' '')" "--items=,"
run_stringlist_test "StringListEmptyItems" fish "('' 'a' '' 'b' '')" "--items=,a,,b,"
run_stringlist_test "StringListWhitespace" fish $'(\' a \' \' hello world\' \'\tfoo \' \'  \')' $'--items= a , hello world,\tfoo ,  '
run_stringlist_test "StringListOverride" fish "('c' 'd')" "--items=a,b" "--other=separate" "--items=c,d"
run_stringlist_test "StringListClear" fish "()" "--items=a,b" "--items="
run_stringlist_test "StringListAfterClear" fish "('c')" "--items=a,b" "--items=" "--items=c"
run_stringlist_test "StringListDash" fish "('-n')" "--items=-n"
# Fish command substitutions still split values containing newlines.
run_stringlist_test "StringListNewline" bash $'(\'a\nb\' \'c\n\')' $'--items=a\nb,c\n'
TEST_COMPARE_LIST=$', a , hello world,\tb,' \
  run_stringlist_test "StringListEnv" fish $'(\'\' \' a \' \' hello world\' \'\tb\' \'\')'
TEST_COMPARE_LIST=$'a\nb,c,' \
  run_stringlist_test "StringListEnvNewline" bash $'(\'a\nb\' \'c\' \'\')'
TEST_COMPARE_LIST="env,value" \
  run_stringlist_test "StringListClearWithEnv" fish "()" "--items=a,b" "--items="

echo "All tests passed."
