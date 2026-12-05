"""
파일: scripts/test_check_headers.py
목적: 헤더 주석 검사기가 규칙을 실제로 막는지(헤더 없음·키 누락·없는 연관 경로) 증명한다.
기능:
  - test_올바른_헤더는_통과한다 / test_헤더가_없으면_실패한다
  - test_키가_빠지면_실패한다 / test_파일_경로가_다르면_실패한다
  - test_없는_연관_경로는_실패한다 / test_예정_표시는_경로를_검사하지_않는다
  - test_글로브_경로는_검사하지_않는다 / test_설명문은_경로로_보지_않는다
  - test_지시문서_줄이_없으면_실패한다 / test_지시문서_예외는_루트_두_파일과_docs_뿐
  - test_헤더_뒤_패키지_주석은_헤더가_아니다 / test_윈도우_경로_구분자_정규화
  - test_검사_대상_선별 / test_블록_주석_헤더_추출 / test_JSON_메타 (W01-01 수용 기준)
연관:
  - scripts/check_headers.py — 시험 대상
  - docs/ai-tasks/00-공통규칙.md — 6장 주석 규칙
  - .github/workflows/ci.yml — headers job 이 pytest 로 실행
  - Taskfile.yml — task lint 가 검사기를 실행
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
"""

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import check_headers as ch  # noqa: E402  (경로 추가 뒤에 임포트해야 한다)

# 시험용 가짜 저장소: 이 경로만 "존재한다"고 본다
EXISTING = {
    "internal/app/lot_handlers.go",
    "docs/ai-tasks/w01/W01-01-repo-bootstrap.md",
    "Taskfile.yml",
}


def exists(path: str) -> bool:
    """exists 는 시험용 존재 판정 함수. 실제 파일 시스템을 건드리지 않는다."""
    return path in EXISTING


GOOD_GO = """\
// 파일: internal/execution/trackin.go
// 목적: LOT 작업 시작을 한 트랜잭션으로 처리한다.
// 기능:
//   - Service.TrackIn: 조건 재확인 → run 생성
// 연관:
//   - internal/app/lot_handlers.go — 핸들러가 호출
//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
//   - 요구사항: FR-EXE-01~05 / TC-EXE-001~006

package execution
"""

DOC_GO = """\
// 파일: cmd/wafermes/doc.go
// 목적: 패키지 설명을 한 곳에 둔다.
// 기능: package main 문서 주석
// 연관:
//   - Taskfile.yml — task run 이 호출
//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md

// Package main 은 실행 파일이다. 분기는 main.go 의 run 이 한다.
package main
"""


def test_올바른_헤더는_통과한다():
    """올바른 헤더는 이유 목록이 비어야 한다. 대상: scripts/check_headers.py check_text."""
    assert ch.check_text("internal/execution/trackin.go", GOOD_GO, exists) == []


def test_헤더가_없으면_실패한다():
    """헤더 없는 임시 파일은 실패해야 한다 (W01-01 수용 기준)."""
    reasons = ch.check_text("internal/tmp.go", "package tmp\n", exists)
    assert reasons and "헤더 주석이 없다" in reasons[0]


def test_키가_빠지면_실패한다():
    """네 키 중 하나라도 빠지면 그 키 이름이 이유에 나와야 한다."""
    text = "// 파일: internal/x.go\n// 목적: 설명\n\npackage x\n"
    reasons = ch.check_text("internal/x.go", text, exists)
    assert any("기능" in r and "연관" in r for r in reasons)


def test_파일_경로가_다르면_실패한다():
    """복사해 붙인 헤더(파일: 값이 실제 경로와 다름)를 잡아야 한다."""
    reasons = ch.check_text("internal/execution/other.go", GOOD_GO, exists)
    assert any("실제 경로와 다르다" in r for r in reasons)


def test_없는_연관_경로는_실패한다():
    """연관에 적은 경로가 없으면 실패해야 한다 (W01-01 수용 기준)."""
    text = GOOD_GO.replace(
        "//   - internal/app/lot_handlers.go — 핸들러가 호출",
        "//   - internal/app/ghost.go — 없는 파일",
    )
    reasons = ch.check_text("internal/execution/trackin.go", text, exists)
    assert any("경로가 없다" in r and "ghost.go" in r for r in reasons)


def test_예정_표시는_경로를_검사하지_않는다():
    """(예정 Wxx-xx) 줄은 아직 없는 파일이므로 존재 검사를 건너뛴다."""
    text = GOOD_GO.replace(
        "//   - internal/app/lot_handlers.go — 핸들러가 호출",
        "//   - (예정 W07-01) internal/execution/qtime.go — 타이머 생성",
    )
    assert ch.check_text("internal/execution/trackin.go", text, exists) == []


def test_글로브_경로는_검사하지_않는다():
    """db/queries/*.sql 처럼 글로브가 든 토큰과 그 꼬리는 경로 존재 검사를 하지 않는다."""
    text = GOOD_GO.replace(
        "//   - internal/app/lot_handlers.go — 핸들러가 호출",
        "//   - db/queries/*.sql — 입력 쿼리",
    )
    assert ch.check_text("internal/execution/trackin.go", text, exists) == []
    assert ch.extract_paths("  - db/migrations/*.up.sql — 스키마") == []


def test_설명문은_경로로_보지_않는다():
    """`- 경로 — 설명` 에서 `—` 뒤 설명문에 적힌 파일 이름은 경로 검사 대상이 아니다."""
    text = GOOD_GO.replace(
        "//   - internal/app/lot_handlers.go — 핸들러가 호출",
        "//   - Taskfile.yml — vite.config.ts 설명에 적힌 이름은 검사하지 않는다",
    )
    assert ch.check_text("internal/execution/trackin.go", text, exists) == []


def test_지시문서_줄이_없으면_실패한다():
    """코드 파일의 연관에는 지시문서 줄이 있어야 한다."""
    text = GOOD_GO.replace(
        "//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md\n", ""
    )
    reasons = ch.check_text("internal/execution/trackin.go", text, exists)
    assert any("지시문서" in r for r in reasons)


def test_지시문서_예외는_루트_두_파일과_docs_뿐():
    """예외는 루트 CLAUDE.md·README.md 와 docs/ 아래 문서뿐. .github/ 는 예외가 아니다."""
    assert ch.needs_instruction_doc("CLAUDE.md") is False
    assert ch.needs_instruction_doc("README.md") is False
    assert ch.needs_instruction_doc("docs/ai-tasks/README.md") is False
    assert ch.needs_instruction_doc("docs/WaferMES/03-WBS.md") is False
    assert ch.needs_instruction_doc(".github/pull_request_template.md") is True
    assert ch.needs_instruction_doc("NOTES.md") is True
    assert ch.needs_instruction_doc("cmd/wafermes/main.go") is True


def test_헤더_뒤_패키지_주석은_헤더가_아니다():
    """헤더와 빈 줄 뒤에 오는 패키지 문서 주석(doc.go)은 `연관:`에 섞이지 않는다."""
    assert ch.check_text("cmd/wafermes/doc.go", DOC_GO, exists) == []


def test_윈도우_경로_구분자_정규화():
    """윈도우에서 받은 `\\` 경로도 `/` 기준으로 비교한다 (로컬·CI 결과가 같아야 한다)."""
    assert ch.normalize("web\\src\\App.tsx") == "web/src/App.tsx"
    assert ch.is_target("web\\src\\App.tsx") is True
    assert ch.check_text("internal\\execution\\trackin.go", GOOD_GO, exists) == []


def test_검사_대상_선별():
    """생성물·의존성·도구 형식 파일은 검사 대상에서 빠진다. 윈도우 전환으로 .ps1 추가, .sh 제외."""
    assert ch.is_target("cmd/wafermes/main.go") is True
    assert ch.is_target("Taskfile.yml") is True
    assert ch.is_target("deploy/compose.dev.yml") is True
    assert ch.is_target("scripts/setup.ps1") is True
    assert ch.is_target("sim/mvp0/equipment.json") is True
    assert ch.is_target("scripts/old.sh") is False
    assert ch.is_target("Makefile") is False
    assert ch.is_target("internal/platform/db/gen/db.go") is False
    assert ch.is_target("web/node_modules/react/index.js") is False
    assert ch.is_target("web/package.json") is False
    assert ch.is_target("go.sum") is False
    assert ch.is_target("web/src/vite-env.d.ts") is False
    assert ch.is_target("web/public/favicon.svg") is False


def test_블록_주석_헤더_추출():
    """Markdown(<!-- -->)·TSX(/* */)·Python(docstring) 헤더도 같은 키로 읽힌다."""
    md = (
        "<!--\n파일: docs/x.md\n목적: 설명\n기능: 목록\n연관:\n"
        "  - Taskfile.yml — 관계\n-->\n\n# 제목\n"
    )
    assert ch.check_text("docs/x.md", md, exists) == []
    tsx = (
        "/**\n * 파일: web/src/App.tsx\n * 목적: 설명\n * 기능: 목록\n * 연관:\n"
        " *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md\n */\n\n"
        "export default function App() { return null }\n"
    )
    assert ch.check_text("web/src/App.tsx", tsx, exists) == []
    py = (
        '"""\n파일: sim/mvp0/runner.py\n목적: 설명\n기능: 목록\n연관:\n'
        "  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md\n"
        '"""\n\nimport os\n'
    )
    assert ch.check_text("sim/mvp0/runner.py", py, exists) == []


def test_JSON_메타():
    """우리 형식 JSON 은 최상위 _meta 에 같은 네 키를 둬야 한다."""
    good = (
        '{"_meta": {"파일": "sim/mvp0/equipment.json", "목적": "설명", "기능": "목록",'
        ' "연관": ["Taskfile.yml — 관계", "지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md"]},'
        ' "items": []}'
    )
    assert ch.check_json_text("sim/mvp0/equipment.json", good, exists) == []
    bad = '{"items": []}'
    reasons = ch.check_json_text("sim/mvp0/equipment.json", bad, exists)
    assert any("_meta" in r for r in reasons)
