#!/usr/bin/env python3
"""
파일: scripts/check_headers.py
목적: 모든 파일 맨 위의 헤더 주석(파일·목적·기능·연관)이 00-공통규칙 6장 형식을 지키는지 CI에서 검사한다.
기능:
  - normalize: 윈도우 경로 구분자(\\)를 / 로 바꿔 비교 기준을 하나로 만든다
  - is_target: git 이 아는 파일 중 검사 대상 선별 (확장자·제외 목록)
  - extract_header: 앞 60줄에서 맨 위 주석 블록만 뽑아 주석 기호를 제거
  - parse_header: 네 키(파일·목적·기능·연관)와 이어지는 줄을 묶음
  - needs_instruction_doc: 지시문서 줄 필수 여부 (예외는 루트 CLAUDE.md·README.md 와 docs/ 아래 문서)
  - check_text: 키 존재·비어 있지 않음, `파일:` 값 = 실제 경로, `지시문서:` 줄, `연관:` 경로 존재
  - check_json_text: 우리 형식 JSON(sim/**, seed/**)의 최상위 _meta 검사
  - main: 실패 파일별 이유를 출력하고 종료 코드 1
연관:
  - docs/ai-tasks/00-공통규칙.md — 6장 주석 규칙 (이 검사기의 기준)
  - scripts/test_check_headers.py — 이 검사기의 시험 (pytest)
  - Taskfile.yml — task check-headers / task lint 가 실행
  - .github/workflows/ci.yml — headers job 이 실행
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

from __future__ import annotations

import json
import re
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent

# 헤더에 반드시 있어야 하는 네 키
KEYS = ("파일", "목적", "기능", "연관")

# 검사 대상 확장자·파일명 (00-초기설정 윈도우 전환: .sh 없음, .ps1 포함)
CHECK_EXTS = {".go", ".sql", ".py", ".ts", ".tsx", ".yaml", ".yml", ".ps1", ".md"}
CHECK_NAMES = {"Dockerfile"}

# 우리가 형식을 정한 JSON (최상위 _meta 로 검사)
OURS_JSON_DIRS = ("sim/", "seed/")

# 제외: 생성물·의존성·도구 형식 파일
EXCLUDE_DIRS = ("internal/platform/db/gen/", "web/node_modules/", "web/dist/")
EXCLUDE_FILES = {"go.sum", "web/package-lock.json", "web/src/vite-env.d.ts"}

# `지시문서:` 줄을 요구하지 않는 파일 — 루트의 이 두 개와 docs/ 아래 문서뿐
EXEMPT_ROOT_DOCS = {"CLAUDE.md", "README.md"}

# `연관:` 줄에서 경로로 인정할 확장자 (버전 문자열 같은 것을 경로로 오인하지 않게 한다)
PATH_EXTS = {
    "go", "sql", "py", "ts", "tsx", "js", "jsx", "mjs", "cjs", "json", "yaml", "yml",
    "ps1", "md", "css", "html", "svg", "png", "jpg", "mod", "sum", "example", "toml", "tmpl",
}
PATH_NAMES = {"Dockerfile"}

# 경로처럼 보이는 토큰: (폴더/)* 이름.확장자. 앞에 글로브(*)가 붙은 꼬리는 잡지 않는다
_PATH_TOKEN = re.compile(r"(?<![\w./\\*-])((?:[\w.@-]+/)*[\w.@-]+\.[A-Za-z0-9]+)")
_KEY_LINE = re.compile(r"^(파일|목적|기능|연관)\s*[:：]\s*(.*)$")

# 블록 주석 (시작, 끝)
_BLOCKS = (("/*", "*/"), ("<!--", "-->"), ('"""', '"""'), ("'''", "'''"))
# 한 줄 주석 기호
_LINE_MARKS = ("#!", "#", "//", "--")


def normalize(path: str) -> str:
    """normalize 는 윈도우 경로 구분자를 / 로 바꾼다.

    호출: is_target, check_text, main. 로컬(윈도우)과 CI(리눅스)가 같은 문자열로 비교하게 한다.
    """
    return path.replace("\\", "/")


def is_target(rel_path: str) -> bool:
    """is_target 은 저장소 루트 기준 경로가 헤더 검사 대상인지 판정한다.

    호출: main 이 git 목록을 걸러낼 때, 그리고 시험에서 직접.
    제외: 생성물(internal/platform/db/gen), 의존성(web/node_modules), 빌드물(web/dist),
          도구가 형식을 정한 파일(go.sum, package-lock.json, vite-env.d.ts, 그 밖의 *.json).
    """
    rel_path = normalize(rel_path)
    if any(rel_path.startswith(d) for d in EXCLUDE_DIRS):
        return False
    if rel_path in EXCLUDE_FILES:
        return False
    name = rel_path.rsplit("/", 1)[-1]
    if name in CHECK_NAMES:
        return True
    if re.fullmatch(r"compose.*\.ya?ml", name):
        return True
    suffix = Path(name).suffix
    if suffix == ".json":
        # 우리가 형식을 정한 JSON 만 검사한다 (최상위 _meta)
        return rel_path.startswith(OURS_JSON_DIRS)
    return suffix in CHECK_EXTS


def _strip_marks(line: str) -> str:
    """_strip_marks 는 한 줄에서 주석 기호와 앞 공백을 벗겨 본문만 남긴다."""
    s = line.strip()
    for mark in ("<!--", "-->", "/*", "*/", '"""', "'''"):
        if s.startswith(mark):
            s = s[len(mark):]
        if s.endswith(mark):
            s = s[: -len(mark)]
    s = s.strip()
    for mark in _LINE_MARKS:
        if s.startswith(mark):
            s = s[len(mark):]
            break
    if s.startswith("*") and not s.startswith("*/"):
        s = s[1:]
    return s.rstrip()


def extract_header(text: str, max_lines: int = 60) -> list[str]:
    """extract_header 는 앞 max_lines 줄에서 맨 위 주석 블록만 뽑아 본문 줄 목록으로 돌려준다.

    호출: check_text. 맨 위 주석 블록 하나만 읽는다. 주석이 아닌 줄이나 (블록 주석 밖의)
          빈 줄을 만나면 멈춘다 — Go 는 헤더와 package 사이에 빈 줄을 두므로, 그 뒤의
          패키지 문서 주석(doc.go)은 헤더에 섞이지 않는다.
    반환: 주석 기호를 벗긴 줄 목록. 맨 위가 주석이 아니면 빈 목록.
    """
    out: list[str] = []
    closing: str | None = None
    for raw in text.splitlines()[:max_lines]:
        s = raw.strip()
        if closing is not None:  # 블록 주석 안
            if closing in s:
                out.append(_strip_marks(s.split(closing, 1)[0]))
                closing = None
            else:
                out.append(_strip_marks(s))
            continue
        if not s:
            if out:
                break  # 블록 주석 밖의 빈 줄 → 헤더 블록 끝
            continue
        opened = None
        for start, end in _BLOCKS:
            if s.startswith(start):
                rest = s[len(start):]
                if end in rest:
                    out.append(_strip_marks(rest.split(end, 1)[0]))
                else:
                    out.append(_strip_marks(rest))
                    opened = end
                break
        if opened is not None:
            closing = opened
            continue
        if any(s.startswith(m) for m in _LINE_MARKS):
            out.append(_strip_marks(s))
            continue
        break  # 주석이 아닌 줄 → 헤더 블록 끝
    return [ln for ln in out if ln.strip()] if out else []


def parse_header(lines: list[str]) -> dict[str, list[str]]:
    """parse_header 는 헤더 줄 목록을 키별 값 목록으로 묶는다.

    호출: check_text. `기능:`·`연관:` 처럼 여러 줄에 걸친 값은 다음 키가 나오기 전까지 모은다.
    """
    data: dict[str, list[str]] = {}
    current: str | None = None
    for ln in lines:
        m = _KEY_LINE.match(ln.strip())
        if m:
            current = m.group(1)
            rest = m.group(2).strip()
            data[current] = [rest] if rest else []
        elif current is not None and ln.strip():
            data[current].append(ln.strip())
    return data


def extract_paths(line: str) -> list[str]:
    """extract_paths 는 `연관:` 한 줄에서 저장소 경로로 보이는 토큰만 뽑는다.

    호출: check_text, check_json_text.
    규칙: 00-공통규칙 6장의 `- 경로 — 관계 설명` 형식이므로 `—` 앞부분만 경로로 본다
          (설명문에 적은 파일 이름을 경로로 오인하지 않게 한다). 확장자가 PATH_EXTS 에
          있는 토큰만 경로로 보고, 글로브(*)가 든 토큰은 건너뛴다.
    """
    line = line.split("—", 1)[0]
    found: list[str] = []
    for token in _PATH_TOKEN.findall(line):
        if "*" in token:
            continue
        ext = token.rsplit(".", 1)[-1].lower()
        if ext in PATH_EXTS:
            found.append(token)
    for name in PATH_NAMES:
        if re.search(rf"(?<![\w./-]){name}(?![\w./-])", line):
            found.append(name)
    return found


def needs_instruction_doc(rel_path: str) -> bool:
    """needs_instruction_doc 은 그 파일의 `연관:`에 `지시문서:` 줄이 필요한지 판정한다.

    예외는 두 가지뿐이다: 저장소 루트의 CLAUDE.md·README.md, 그리고 docs/ 아래 문서
    (그 문서 자신이 지시문서이거나 기준 문서다). `.github/` 아래 파일은 예외가 아니다.
    """
    rel_path = normalize(rel_path)
    if rel_path in EXEMPT_ROOT_DOCS:
        return False
    if rel_path.startswith("docs/") and rel_path.endswith(".md"):
        return False
    return True


def check_text(rel_path: str, text: str, exists) -> list[str]:
    """check_text 는 파일 본문을 받아 헤더 규칙 위반 이유 목록을 돌려준다 (빈 목록이면 통과).

    호출: main, 그리고 시험. exists 는 경로 존재를 판정하는 함수 (시험에서 바꿔 끼운다).
    검사: 네 키 존재·비어 있지 않음, `파일:` 값 = rel_path, `지시문서:` 줄, `연관:` 경로 존재.
    """
    rel_path = normalize(rel_path)
    reasons: list[str] = []
    lines = extract_header(text)
    if not lines:
        return ["맨 위에 헤더 주석이 없다 (00-공통규칙 6장)"]

    header = parse_header(lines)
    missing = [k for k in KEYS if k not in header]
    if missing:
        reasons.append("헤더 키 없음: " + ", ".join(missing))

    if "파일" in header:
        value = " ".join(header["파일"]).strip()
        if not value:
            reasons.append("`파일:` 값이 비어 있다")
        elif normalize(value) != rel_path:
            reasons.append(f"`파일:` 값이 실제 경로와 다르다: '{value}' ≠ '{rel_path}'")

    for key in ("목적", "기능", "연관"):
        if key in header and not "".join(header[key]).strip():
            reasons.append(f"`{key}:` 값이 비어 있다")

    related = header.get("연관", [])
    if related and needs_instruction_doc(rel_path):
        if not any(re.search(r"지시문서\s*[:：]", ln) for ln in related):
            reasons.append("`연관:`에 `지시문서:` 줄이 없다")

    for ln in related:
        if "(예정 W" in ln:  # 뒤 작업에서 생길 파일 → 존재 검사 안 함
            continue
        for path in extract_paths(ln):
            if not exists(path):
                reasons.append(f"`연관:`의 경로가 없다: {path}  ← {ln.strip()}")
    return reasons


def check_json_text(rel_path: str, text: str, exists) -> list[str]:
    """check_json_text 는 우리 형식 JSON 의 최상위 _meta 가 같은 네 키를 갖췄는지 검사한다.

    호출: main, 그리고 시험. JSON 은 주석을 쓸 수 없으므로 _meta 키로 헤더를 대신한다.
    """
    rel_path = normalize(rel_path)
    try:
        data = json.loads(text)
    except json.JSONDecodeError as err:
        return [f"JSON 파싱 실패: {err}"]
    if not isinstance(data, dict) or not isinstance(data.get("_meta"), dict):
        return ["최상위 `_meta` 객체가 없다 (00-공통규칙 6장 JSON 규칙)"]

    meta = data["_meta"]
    reasons: list[str] = []
    missing = [k for k in KEYS if k not in meta]
    if missing:
        reasons.append("_meta 키 없음: " + ", ".join(missing))

    if "파일" in meta and normalize(str(meta["파일"]).strip()) != rel_path:
        reasons.append(f"_meta `파일:` 값이 실제 경로와 다르다: '{meta['파일']}' ≠ '{rel_path}'")

    related: list[str] = []
    for key in ("목적", "기능", "연관"):
        if key not in meta:
            continue
        value = meta[key]
        flat = [str(v) for v in (value if isinstance(value, list) else [value])]
        if not "".join(flat).strip():
            reasons.append(f"_meta `{key}:` 값이 비어 있다")
        if key == "연관":
            related = flat

    if related and needs_instruction_doc(rel_path):
        if not any(re.search(r"지시문서\s*[:：]", ln) for ln in related):
            reasons.append("_meta `연관:`에 `지시문서:` 줄이 없다")
    for ln in related:
        if "(예정 W" in ln:
            continue
        for path in extract_paths(ln):
            if not exists(path):
                reasons.append(f"_meta `연관:`의 경로가 없다: {path}  ← {ln.strip()}")
    return reasons


def git_files(repo_root: Path) -> list[str]:
    """git_files 는 git 이 아는 파일(추적 중 + 무시되지 않은 새 파일) 목록을 돌려준다.

    호출: main. 커밋 전에도 검사가 의미 있게 돌도록 --others 를 함께 쓴다.
    """
    out = subprocess.run(
        ["git", "ls-files", "--cached", "--others", "--exclude-standard"],
        cwd=repo_root, capture_output=True, text=True, check=True,
    ).stdout
    return sorted({normalize(line.strip()) for line in out.splitlines() if line.strip()})


def main(argv: list[str] | None = None) -> int:
    """main 은 저장소 전체를 검사하고 실패 파일별 이유를 출력한다. 실패가 있으면 1을 돌려준다.

    호출: CI(headers job), task check-headers, task lint.
    """
    argv = sys.argv[1:] if argv is None else argv
    repo_root = Path(argv[0]).resolve() if argv else REPO_ROOT

    def exists(path: str) -> bool:
        return (repo_root / path).exists()

    failures: dict[str, list[str]] = {}
    checked = 0
    for rel_path in git_files(repo_root):
        if not is_target(rel_path):
            continue
        full = repo_root / rel_path
        if not full.is_file():
            continue
        try:
            text = full.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            continue  # 바이너리는 검사하지 않는다
        checked += 1
        if rel_path.endswith(".json"):
            reasons = check_json_text(rel_path, text, exists)
        else:
            reasons = check_text(rel_path, text, exists)
        if reasons:
            failures[rel_path] = reasons

    for rel_path in sorted(failures):
        print(f"FAIL {rel_path}")
        for reason in failures[rel_path]:
            print(f"     - {reason}")
    print(f"헤더 검사: 대상 {checked}개, 실패 {len(failures)}개")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
