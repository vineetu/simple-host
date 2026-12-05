// Compare the dispatches in the embedded JavaScript with the Go code that supplies them.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, test } from "@playwright/test";
import ts from "typescript";

const root = join(import.meta.dirname, "../../../next/products/hack");
const read = (path: string) => readFileSync(join(root, path), "utf8");
const matches = (text: string, pattern: RegExp) => [...text.matchAll(pattern)].map(m => m[1]);
const quoted = (text: string) => matches(text, /"([^"]*)"/g);
const unique = (values: string[]) => [...new Set(values)].sort();

function toolEnum(file: string, field: string, tool?: string) {
  const rows = read("tools/rows_" + file + ".go");
  const row = tool ? rows.split('handle("' + tool + '"')[1].split("handle(")[0] : rows;
  const declaration = row.match(new RegExp(`"${field}!?", enum\\("[^"]*", ([^)]*)\\)`));
  expect(declaration, field).toBeTruthy();
  return quoted(declaration![1]);
}

// Keep each predicate attached to its operand. "open" in an event stage is valid
// even though it would be a bug in an assignment mode. Lookups and switch cases
// need the same checks as equality tests.
function branches(file: string) {
  const source = ts.createSourceFile(file, read("tools/screens/hack-" + file + ".js"), ts.ScriptTarget.Latest, true, ts.ScriptKind.JS);
  const uses: [string, string][] = [];
  const tables = new Map<string, string[]>();
  const scopes = [new Map<string, string>()];
  function recordValue(operand: ts.Expression, value: string) {
    const name = key(operand);
    uses.push([name, value]);
    for (let i = scopes.length - 1; i >= 0; i--) {
      const alias = scopes[i].get(name);
      if (alias !== undefined) {
        if (alias) uses.push([alias, value]);
        break;
      }
    }
  }
  function unwrap(n: ts.Expression): ts.Expression {
    return ts.isParenthesizedExpression(n) ? unwrap(n.expression) : n;
  }
  function key(n: ts.Expression): string {
    n = unwrap(n);
    if (ts.isElementAccessExpression(n) && ts.isStringLiteralLike(n.argumentExpression)) {
      return key(n.expression) + "." + n.argumentExpression.text;
    }
    if (ts.isCallExpression(n) && n.expression.getText() === "optional" && n.arguments.length === 2 && ts.isStringLiteralLike(n.arguments[1])) {
      return key(n.arguments[0]) + "." + n.arguments[1].text;
    }
    return n.getText().replaceAll("?.", ".");
  }
  function keys(n: ts.Expression): string[] | undefined {
    n = unwrap(n);
    if (ts.isArrayLiteralExpression(n)) return n.elements.filter(ts.isStringLiteralLike).map(x => x.text);
    if (ts.isObjectLiteralExpression(n)) return n.properties.flatMap(p => p.name ? [p.name.getText().replace(/^["']|["']$/g, "")] : []);
    if (ts.isNewExpression(n) && n.expression.getText() === "Set" && n.arguments?.length) return keys(n.arguments[0]);
    if (ts.isPropertyAccessExpression(n) && n.expression.getText() === "ui") return tables.get(n.name.text);
    return tables.get(key(n));
  }
  function record(operand: ts.Expression, value: ts.Expression) {
    if (ts.isStringLiteralLike(value)) recordValue(operand, value.text);
    if (value.kind === ts.SyntaxKind.TrueKeyword || value.kind === ts.SyntaxKind.FalseKeyword) {
      recordValue(operand, value.getText());
    }
  }
  function visit(n: ts.Node) {
    const scoped = ts.isBlock(n) || ts.isFunctionLike(n);
    if (scoped) scopes.push(new Map());
    if (ts.isVariableDeclaration(n) && n.initializer) {
      // Follow direct field aliases such as const mode = settings.assignment_mode.
      scopes[scopes.length - 1].set(n.name.getText(), ts.isPropertyAccessExpression(n.initializer) ? key(n.initializer) : "");
      const values = keys(n.initializer);
      if (values) tables.set(n.name.getText(), values);
    } else if (ts.isBinaryExpression(n) && ["==", "!=", "===", "!=="].includes(n.operatorToken.getText())) {
      record(n.left, n.right);
      record(n.right, n.left);
    } else if (ts.isSwitchStatement(n)) {
      for (const c of n.caseBlock.clauses) if (ts.isCaseClause(c)) record(n.expression, c.expression);
    } else if (ts.isCallExpression(n) && ts.isPropertyAccessExpression(n.expression) && ["includes", "has"].includes(n.expression.name.text) && n.arguments.length) {
      for (const v of keys(n.expression.expression) || []) recordValue(n.arguments[0], v);
    } else if (ts.isBinaryExpression(n) && n.operatorToken.kind === ts.SyntaxKind.BarBarToken && key(n.left) === "data.view") {
      record(n.left, n.right);
    } else if (ts.isElementAccessExpression(n)) {
      for (const v of keys(n.expression) || []) recordValue(n.argumentExpression, v);
    }
    ts.forEachChild(n, visit);
    if (scoped) scopes.pop();
  }
  visit(source);
  return {
    field(pattern: RegExp) { return uses.filter(([operand]) => pattern.test(operand)).map(([, value]) => value); },
    table(name: string) {
      expect.soft(tables.has(name), file + " " + name).toBe(true);
      return tables.get(name) || [];
    },
  };
}

test("both embedded cards use the server's value vocabulary", () => {
  const org = branches("organiser-bundle"), judge = branches("judge-bundle");
  const orgView = branches("organiser-view"), judgeView = branches("judge-view");
  const cards = [org, judge, orgView, judgeView];
  const all = (field: RegExp) => cards.flatMap(c => c.field(field));
  function covers(name: string, actual: string[], server: string[], sharedBranch: string[] = []) {
    // Name values that intentionally share the ordinary/default branch. An added
    // server value must acquire explicit handling or be reviewed for that branch.
    expect.soft(unique([...actual, ...sharedBranch]), name).toEqual(unique(server));
  }

  const stages = quoted(read("core/rules/hackevents/stages.go").match(/var Stages = \[\]string\{(.*?)\}/)![1]);
  const members = read("core/members.go");
  const roles = quoted(members.match(/const \(\s*Organiser\s*=[^)]*/s)![0]);
  const modes = toolEnum("judging", "assignment_mode");
  const maturity = toolEnum("entries", "maturity");
  for (const card of [org, judge]) {
    covers("stage labels", card.table("stages"), stages);
    covers("deadlines by stage", card.table("DEADLINES_BY_STAGE"), stages);
    covers("role labels", card.field(/^role$/), roles);
    covers("maturity badges", card.table("MATURITY"), maturity, [""]);
  }
  covers("maturity predicates", all(/\.maturity$/), maturity, [""]);
  covers("stage announcement", org.field(/^move$/), [...stages, "publish_results"]);
  covers("stage predicates", all(/(?:^|\.)stage$|^(?:next|target|s)$/), stages);
  for (const table of ["STAGE_ORDER", "STAGE_ORDER2"]) covers(table, org.table(table), stages);
  covers("assignment predicates in both adapters and bundles", all(/(?:^|\.)assignment_mode$/), modes);
  for (const card of [org, judge]) covers("assignment mode", card.field(/(?:^|\.)assignment_mode$/), modes);
  covers("setup mode labels", org.table("modes"), modes);
  covers("judge queue empty text", judge.table("empty"), modes);
  covers("score mode (both modes pass through)", all(/\.score_mode$/), toolEnum("judging", "score_mode"), ["raw", "normalised"]);
  covers("membership roles", all(/^(?:p|ctx)\.role$/), roles);
  covers("invite availability", all(/^info\.open$/), ["true", "false"], ["true"]);
  covers("operator inspection flag", orgView.field(/^view\.admin_view$/), ["true", "false"], ["false"]);
  const statuses = matches(members, /^\s*Status\w+\s*= "(\w+)"/gm);
  covers("membership translation and waiting filter", orgView.field(/^p\.status$/), statuses);
  covers("membership translation", orgView.table("approval"), statuses);
  covers("approval labels", org.field(/\.approval_status$/), matches(read("events/list.go").split("func approval(")[1].split("func can(")[0], /return "(\w+)"/g), ["approved"]);
  covers("application list", org.field(/\.status$/), ["pending"]);
  const decisions = toolEnum("people", "decision");
  covers("application decision confirmation", org.field(/^decision$/), decisions, ["approved"]);
  covers("application decision summary", orgView.field(/^args\.decision$/), decisions, ["rejected"]);
  covers("regenerated link", orgView.field(/^args\.kind$/), toolEnum("people", "kind", "hack_regenerate_code"), ["join"]);

  const checklist = read("events/next.go");
  covers("checklist state", all(/\.state$/), matches(checklist.split("func done(")[1].split("// judgeList")[0], /return "(\w+)"/g));
  const stageConstants = new Map([...read("core/events.go").matchAll(/^\s*(\w+)\s*= "(\w+)"/gm)].map(m => [m[1], m[2]]));
  const nextStages = matches(checklist, /stage: core\.(\w+)/g).map(name => stageConstants.get(name)!);
  covers("checklist stage destinations", org.field(/^step\.stage$/), nextStages);
  covers("next step", org.field(/^step\.kind$/), matches(checklist, /kind: "(\w+)"/g));
  const notices = read("events/list.go").split("func (h *handler) needs(")[1].split("case x.Role == core.Judge")[0];
  covers("organiser notices", org.field(/^n\.kind$/), matches(notices, /"kind": "(\w+)"/g), ["news"]);
  covers("organiser notice destination", org.field(/^(?:n\.)?section$/), matches(notices, /"section": "(\w+)"/g), ["people"]);
  const schedule = read("content/schedule.go");
  const cueKeys = matches(schedule, /Key: "(\w+)"[^\n]+Prompt: "\w+"/g);
  cueKeys.push(...matches(schedule, /r := FixedRow\{Key: "(\w+)"[^}]*\}[^}]*?r\.Prompt = "\w+"/g));
  covers("schedule cue", org.field(/^c\.key$/), [...cueKeys, ...matches(schedule, /key = "(\w+)"/g)], ["row"]);
  covers("schedule move", org.table("MOVES"), matches(read("content/doc.go").split("var ScheduleMoves = ")[1].split("}")[0], /"(\w+)":/g));

  const scoring = read("core/rules/hackentries/scoring.go") + read("results/standings.go");
  covers("saved tie override", all(/\.tie_decider$/), matches(scoring, /\.TieDecider = (?:&r, )?"(\w*)"/g), ["", "score", "criterion", "unresolved"]);
  const screens = toolEnum("screens", "view");
  for (const tab of ["IN_FRAME_VIEWS", "VIEW_ORDER", "VIEW_LABELS"]) covers(tab, orgView.table(tab), screens);
  covers("in-frame organiser destinations", org.table("IN_FRAME"), screens);
  covers("organiser opening view", orgView.field(/^data\.view$/), screens, ["people", "judging"]);
  const showJudge = read("tools/views.go").split("func showJudge(")[1];
  covers("judge opening view", judgeView.field(/^data\.view$/), [...matches(showJudge, /"view": "(\w+)"/g), ...matches(showJudge, /out\["view"\], out\["team"\] = "(\w+)"/g)]);
  covers("screenshot types", judgeView.field(/\.content_type$/), matches(read("entries/input.go"), /return "(image\/[^"]+)", true/g));
  const refusals = read("core/core.go");
  covers("organiser access refusals", orgView.table("GONE"), matches(refusals, /Err(?:SignIn|EventNotFound|NotMember|Waiting|TurnedDown|NotYourRole|TakenDown)\s*= web.Refuse\([^,]+, "(\w+)"/g));
  covers("judge invite refusal", judge.field(/\.code$/), matches(refusals, /ErrEventNotFound\s*= web.Refuse\([^,]+, "(\w+)"/g));
  const chatRoles = matches(read("assistant/assistant.go").split("switch ms[i].Role")[1].split("default:")[0], /case "(\w+)":/g);
  covers("Ask message roles", org.field(/(?:^m|list\[0\]|messages\[.*\])\.role$/), chatRoles);
  covers("all role comparisons", all(/(?:^|\.)role$/), [...roles, ...chatRoles]);
  covers("all membership or application statuses", all(/\.status$/).filter(v => !["superseded", "refused"].includes(v)), [...statuses, "pending"]);

  covers("Ask quota refusals", org.field(/^data\.code$/), matches(read("assistant/assistant.go").split("switch ref.Code")[1].split("}")[0], /case "(\w+)":/g), ["provider_error"]);
  // Current tools have no enum (or field) for these legacy website branches.
  covers("retired card predicates", all(/(?:\.judge_first|\.not_frameable_why|\.blocked(?:_reason)?|\.group|\.(?:item_id|target_id)|item\.id)$/), []);
});
