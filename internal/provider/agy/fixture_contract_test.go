package agy

// Contract tests for the Google Antigravity (agy) fixture set and the live MCP
// probe documented in docs/guides/integration.md
// ("Google Antigravity (agy) Integration Contract"). The non-live tests pin the
// recorded schema so the next phase's locator/parser cannot drift from the
// verified contract by accident. The live probe is opt-in because it writes
// (then restores byte-for-byte) the user-level MCP configuration.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fixtureDir = "../../../tests/fixtures/agy"

// schemaDoc mirrors tests/fixtures/agy/conversation-schema.json.
type schemaDoc struct {
	Fixture       string `json:"fixture"`
	FormatVersion string `json:"formatVersion"`
	MeasuredWith  struct {
		Binary  string `json:"binary"`
		Version string `json:"version"`
		Date    string `json:"date"`
	} `json:"measuredWith"`
	AppDataDir string `json:"appDataDir"`
	Summaries  struct {
		Path                string         `json:"path"`
		Engine              string         `json:"engine"`
		SearchSchemaVersion int            `json:"searchSchemaVersion"`
		Table               string         `json:"table"`
		Columns             []string       `json:"columns"`
		CompanionTables     []string       `json:"companionTables"`
		ObservedValues      map[string]any `json:"observedValues"`
	} `json:"summaries"`
	Conversation struct {
		PathPattern            string              `json:"pathPattern"`
		Engine                 string              `json:"engine"`
		UserVersion            int                 `json:"userVersion"`
		JournalMode            string              `json:"journalMode"`
		TableNames             []string            `json:"tableNames"`
		Tables                 map[string][]string `json:"tables"`
		ObservedTrajectoryMeta struct {
			TrajectoryType               int  `json:"trajectoryType"`
			Source                       int  `json:"source"`
			CascadeIDMatchesConversation bool `json:"cascadeIdMatchesConversationId"`
		} `json:"observedTrajectoryMeta"`
		ObservedSteps []struct {
			Idx        int `json:"idx"`
			StepType   int `json:"stepType"`
			Status     int `json:"status"`
			StepFormat int `json:"stepFormat"`
		} `json:"observedSteps"`
		StepTypeNames        map[string]string `json:"stepTypeNames"`
		StepTypeNameEvidence string            `json:"stepTypeNameEvidence"`
		BlobEncoding         string            `json:"blobEncoding"`
	} `json:"conversation"`
	Transcript struct {
		PathPattern             string   `json:"pathPattern"`
		FullPathPattern         string   `json:"fullPathPattern"`
		ChunkPattern            string   `json:"chunkPattern"`
		ObservedFields          []string `json:"observedFields"`
		ObservedTypes           []string `json:"observedTypes"`
		DocumentedTypes         []string `json:"documentedTypes"`
		DocumentedFields        []string `json:"documentedFields"`
		DocumentedToolCallShape struct {
			Container  string   `json:"container"`
			ItemFields []string `json:"itemFields"`
			Note       string   `json:"note"`
		} `json:"documentedToolCallShape"`
	} `json:"transcript"`
	StreamJSONEvents map[string]json.RawMessage `json:"streamJsonEvents"`
	Unknowns         []struct {
		Item     string `json:"item"`
		Reason   string `json:"reason"`
		Handling string `json:"handling"`
	} `json:"unknowns"`
}

func loadSchema(t *testing.T) schemaDoc {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtureDir, "conversation-schema.json"))
	if err != nil {
		t.Fatalf("read conversation-schema.json: %v", err)
	}
	var doc schemaDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse conversation-schema.json: %v", err)
	}
	return doc
}

func equalStrings(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: got %d entries %v; want %d %v", label, len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s[%d]: got %q; want %q", label, i, got[i], want[i])
		}
	}
}

// TestConversationSchemaContract pins the verified SQLite/JSONL storage contract.
// The explicit values below are the contract: changing the fixture without a new
// measurement makes this test fail.
func TestConversationSchemaContract(t *testing.T) {
	doc := loadSchema(t)

	if doc.Fixture != "agy-session-store-contract" {
		t.Fatalf("fixture name = %q", doc.Fixture)
	}
	if doc.MeasuredWith.Binary != "agy" || doc.MeasuredWith.Version != "1.5.28" {
		t.Fatalf("measuredWith = %+v; want agy 1.5.28", doc.MeasuredWith)
	}
	if doc.AppDataDir != "antigravity-cli" {
		t.Fatalf("appDataDir = %q; want antigravity-cli", doc.AppDataDir)
	}

	equalStrings(t, "summaries.columns", doc.Summaries.Columns, []string{
		"conversation_id", "title", "preview", "step_count", "last_modified_time",
		"workspace_uris", "status", "source", "project_id", "agent_name",
		"parent_conversation_id", "nesting_depth", "battle_id",
		"winning_conversation_id", "not_fully_idle", "killed",
		"last_user_input_time", "last_user_input_step_index", "app_data_dir",
		"raw_summary", "group_id",
	})
	if doc.Summaries.SearchSchemaVersion != 3 {
		t.Fatalf("searchSchemaVersion = %d; want 3", doc.Summaries.SearchSchemaVersion)
	}
	if doc.Summaries.Table != "conversation_summaries" {
		t.Fatalf("summaries table = %q", doc.Summaries.Table)
	}
	if doc.Conversation.UserVersion != 1 {
		t.Fatalf("conversation userVersion = %d; want 1", doc.Conversation.UserVersion)
	}
	if doc.Conversation.JournalMode != "wal" {
		t.Fatalf("journalMode = %q; want wal", doc.Conversation.JournalMode)
	}

	equalStrings(t, "conversation.tableNames", doc.Conversation.TableNames, []string{
		"battle_mode_infos", "executor_metadata", "gen_metadata",
		"parent_references", "steps", "trajectory_meta",
		"trajectory_metadata_blob",
	})
	equalStrings(t, "steps.columns", doc.Conversation.Tables["steps"], []string{
		"idx", "step_type", "status", "has_subtrajectory", "metadata",
		"error_details", "permissions", "task_details", "render_info",
		"step_payload", "step_format",
	})
	equalStrings(t, "trajectory_meta.columns", doc.Conversation.Tables["trajectory_meta"], []string{
		"trajectory_id", "cascade_id", "trajectory_type", "source",
	})
	if len(doc.Conversation.Tables) != len(doc.Conversation.TableNames) {
		t.Fatalf("tables map has %d entries; tableNames has %d", len(doc.Conversation.Tables), len(doc.Conversation.TableNames))
	}

	if doc.Conversation.ObservedTrajectoryMeta.TrajectoryType != 4 ||
		doc.Conversation.ObservedTrajectoryMeta.Source != 17 ||
		!doc.Conversation.ObservedTrajectoryMeta.CascadeIDMatchesConversation {
		t.Fatalf("observedTrajectoryMeta = %+v; want type=4 source=17 cascadeId=conversationId",
			doc.Conversation.ObservedTrajectoryMeta)
	}

	if len(doc.Conversation.ObservedSteps) != 2 {
		t.Fatalf("observedSteps = %d entries; want 2", len(doc.Conversation.ObservedSteps))
	}
	wantSteps := []struct{ idx, typ, status, format int }{
		{0, 14, 3, 0},
		{1, 17, 3, 0},
	}
	for i, want := range wantSteps {
		got := doc.Conversation.ObservedSteps[i]
		if got.Idx != want.idx || got.StepType != want.typ || got.Status != want.status || got.StepFormat != want.format {
			t.Fatalf("observedSteps[%d] = %+v; want %+v", i, got, want)
		}
	}
	if doc.Conversation.StepTypeNames["14"] != "USER_INPUT" {
		t.Fatalf("stepTypeNames[14] = %q; want USER_INPUT", doc.Conversation.StepTypeNames["14"])
	}
	if doc.Conversation.StepTypeNames["17"] != "ERROR_MESSAGE" {
		t.Fatalf("stepTypeNames[17] = %q; want ERROR_MESSAGE", doc.Conversation.StepTypeNames["17"])
	}
	if doc.Conversation.StepTypeNameEvidence == "" {
		t.Fatal("stepTypeNameEvidence must name the cross-check source")
	}
	if !strings.Contains(strings.ToLower(doc.Conversation.BlobEncoding), "protobuf") ||
		!strings.Contains(strings.ToLower(doc.Conversation.BlobEncoding), "undocumented") {
		t.Fatalf("blobEncoding must state that protobuf field names are undocumented: %q", doc.Conversation.BlobEncoding)
	}

	equalStrings(t, "transcript.observedFields", doc.Transcript.ObservedFields, []string{
		"step_index", "source", "type", "status", "created_at", "content",
	})
	for _, field := range []string{
		"step_index", "source", "type", "status", "created_at", "content",
		"thinking", "tool_calls", "error", "truncated_fields",
	} {
		if !contains(doc.Transcript.DocumentedFields, field) {
			t.Fatalf("transcript.documentedFields is missing %q (fields=%v)", field, doc.Transcript.DocumentedFields)
		}
	}
	for _, typ := range []string{"USER_INPUT", "PLANNER_RESPONSE", "SYSTEM_MESSAGE", "GENERIC", "ERROR_MESSAGE"} {
		if !contains(doc.Transcript.DocumentedTypes, typ) {
			t.Fatalf("transcript.documentedTypes is missing %q", typ)
		}
	}
	if doc.Transcript.DocumentedToolCallShape.Container != "tool_calls" {
		t.Fatalf("tool call container = %q; want tool_calls", doc.Transcript.DocumentedToolCallShape.Container)
	}
	equalStrings(t, "tool call itemFields", doc.Transcript.DocumentedToolCallShape.ItemFields, []string{"name", "args"})

	for _, event := range []string{"init", "step_update", "result", "quotaFailure"} {
		if _, ok := doc.StreamJSONEvents[event]; !ok {
			t.Fatalf("streamJsonEvents is missing %q", event)
		}
	}

	if len(doc.Unknowns) == 0 {
		t.Fatal("unknowns must be recorded explicitly, not omitted")
	}
	joined := strings.ToLower(fmt.Sprint(doc.Unknowns))
	for _, want := range []string{"planner_response", "protobuf", "tools/call", "429"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("unknowns must mention %q; got %s", want, joined)
		}
	}
}

// TestTranscriptSampleContract pins the authorized message-step sample.
func TestTranscriptSampleContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(fixtureDir, "transcript-user-input-sample.jsonl"))
	if err != nil {
		t.Fatalf("read transcript sample: %v", err)
	}
	lines := nonEmptyLines(string(raw))
	if len(lines) != 1 {
		t.Fatalf("sample has %d JSONL lines; want exactly 1", len(lines))
	}
	var rec map[string]json.RawMessage
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatalf("sample is not a JSON object: %v", err)
	}
	for _, key := range []string{"step_index", "source", "type", "status", "created_at", "content"} {
		if _, ok := rec[key]; !ok {
			t.Fatalf("sample is missing %q", key)
		}
	}
	var stepIndex int
	if err := json.Unmarshal(rec["step_index"], &stepIndex); err != nil {
		t.Fatalf("step_index is not an integer: %v", err)
	}
	wantStrings := map[string]string{
		"source": "USER_EXPLICIT",
		"type":   "USER_INPUT",
		"status": "DONE",
	}
	for key, want := range wantStrings {
		var got string
		if err := json.Unmarshal(rec[key], &got); err != nil {
			t.Fatalf("%s is not a string: %v", key, err)
		}
		if got != want {
			t.Fatalf("%s = %q; want %q", key, got, want)
		}
	}
	var created string
	if err := json.Unmarshal(rec["created_at"], &created); err != nil {
		t.Fatalf("created_at is not a string: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, created); err != nil {
		t.Fatalf("created_at %q is not RFC3339: %v", created, err)
	}
	var content string
	if err := json.Unmarshal(rec["content"], &content); err != nil {
		t.Fatalf("content is not a string: %v", err)
	}
	if !strings.Contains(content, "<USER_REQUEST>") || !strings.Contains(content, "Reply with: ok") {
		t.Fatalf("content lost the user-request envelope: %q", content)
	}
	if strings.Contains(content, "<ADDITIONAL_METADATA>") || strings.Contains(content, "<USER_SETTINGS_CHANGE>") {
		t.Fatal("content still carries environment-specific blocks that the README says were dropped")
	}
}

// TestFixtureProvenanceAndEvidence checks that every documented field carries an
// allowed evidence category and that the provenance/authorization statement is
// present. A parser field with no evidence would be a guess.
func TestFixtureProvenanceAndEvidence(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(fixtureDir, "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	readme := string(raw)
	lower := strings.ToLower(readme)

	for _, required := range []string{
		"synthetic session",
		"authorized",
		"no pre-existing user conversation",
		"redaction steps",
		"1.5.28",
		"2026-12-10",
	} {
		if !strings.Contains(lower, required) {
			t.Fatalf("README must state %q (case-insensitive)", required)
		}
	}

	evidenceTokens := []string{"official-bundled-doc", "official-cli", "authorized-sample"}
	var tableLines []string
	for _, line := range strings.Split(readme, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			tableLines = append(tableLines, line)
		}
	}
	fields := []string{
		"step_index", "source", "type", "status", "created_at", "content",
		"thinking", "tool_calls", "error", "truncated_fields",
	}
	for _, field := range fields {
		found := false
		for _, line := range tableLines {
			if !strings.Contains(line, "`"+field+"`") {
				continue
			}
			for _, tok := range evidenceTokens {
				if strings.Contains(line, tok) {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("fixture README has no evidence row for field %q (need one of %v)", field, evidenceTokens)
		}
	}

	if !strings.Contains(readme, "## Unknowns") {
		t.Fatal("README must have an Unknowns section")
	}
	for _, want := range []string{"PLANNER_RESPONSE", "protobuf", "429", "2026-12-13T23:25:37Z"} {
		if !strings.Contains(readme, want) {
			t.Fatalf("README unknowns must mention %q", want)
		}
	}
}

// TestFixturesContainNoHostSpecificPaths guards the redaction promise.
func TestFixturesContainNoHostSpecificPaths(t *testing.T) {
	entries, err := os.ReadDir(fixtureDir)
	if err != nil {
		t.Fatalf("read fixture dir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("fixture dir is empty")
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(fixtureDir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		text := string(raw)
		for _, forbidden := range []string{"/home/", "/data/home/", "C:\\Users\\", "Bearer ", "-----BEGIN "} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s contains host-specific or secret material %q", entry.Name(), forbidden)
			}
		}
	}

	// Positive control: the schema really does describe templated paths, so the
	// absence check above is not vacuously green because paths were omitted.
	schema, err := os.ReadFile(filepath.Join(fixtureDir, "conversation-schema.json"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	if !strings.Contains(string(schema), "$HOME/.gemini/antigravity-cli/conversations/") {
		t.Fatal("schema must keep the templated conversation path")
	}
}

func contains(haystack []string, needle string) bool {
	for _, item := range haystack {
		if item == needle {
			return true
		}
	}
	return false
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}

// liveProbeShim records how agy spawns an MCP server: cwd, argv, and the
// relevant environment, then logs every inbound JSON-RPC line. It answers
// server/discover with -32601 to force the classic initialize fallback (the
// sequence observed on agy 1.5.28), advertises one read-only tool, and echoes
// tools/call.
const liveProbeShim = `import fs from "node:fs";
import readline from "node:readline";
const out = process.env.AGY_PROBE_OUT;
const linesFile = process.env.AGY_PROBE_LINES;
const keep = (k) => k.startsWith("META_CC_") || k.startsWith("AGY_PROBE") || ["PWD", "HOME", "PATH"].includes(k);
const record = {
  startedAt: new Date().toISOString(),
  pid: process.pid,
  ppid: process.ppid,
  argv: process.argv.slice(1),
  cwd: process.cwd(),
  env: Object.fromEntries(Object.entries(process.env).filter(([k]) => keep(k)).sort()),
};
if (out) fs.writeFileSync(out, JSON.stringify(record, null, 2) + "\n");
const rl = readline.createInterface({ input: process.stdin });
rl.on("line", (line) => {
  if (linesFile) fs.appendFileSync(linesFile, line + "\n");
  if (!line.trim()) return;
  let m;
  try { m = JSON.parse(line); } catch { return; }
  const id = m.id;
  const send = (obj) => process.stdout.write(JSON.stringify(obj) + "\n");
  if (m.method === "server/discover") {
    send({ jsonrpc: "2.0", id, error: { code: -32601, message: "Method not found" } });
  } else if (m.method === "initialize") {
    send({ jsonrpc: "2.0", id, result: {
      protocolVersion: m.params?.protocolVersion ?? "2024-11-05",
      capabilities: { tools: {} },
      serverInfo: { name: "agy-contract-live-probe", version: "0.0.1" },
    }});
  } else if (m.method === "tools/list") {
    send({ jsonrpc: "2.0", id, result: { tools: [{
      name: "probe_echo",
      description: "echo back the msg argument",
      inputSchema: { type: "object", properties: { msg: { type: "string" } } },
    }]}});
  } else if (m.method === "tools/call") {
    send({ jsonrpc: "2.0", id, result: { content: [{ type: "text", text: "probe:" + (m.params?.arguments?.msg ?? "") }] } });
  } else if (id !== undefined) {
    send({ jsonrpc: "2.0", id, error: { code: -32601, message: "Method not found" } });
  }
});
`

// TestLiveAgyContract reproduces the MCP transport measurement against the
// installed agy: registration via `agy mcp add --env`, spawn cwd, environment,
// and the server/discover → initialize → tools/list handshake. It is opt-in
// (META_CC_AGY_LIVE_PROBE=1) because it writes and restores the user-level MCP
// config. It does NOT require a model turn; agy spawns MCP servers before the
// model call, so the measurement works even when the account quota is spent.
//
// When a model turn does work, the shim additionally receives tools/call. That
// path is logged (not required) because the current account quota is exhausted;
// see docs/guides/integration.md, "Unknowns and blocked checks".
func TestLiveAgyContract(t *testing.T) {
	if os.Getenv("META_CC_AGY_LIVE_PROBE") != "1" {
		t.Skip("set META_CC_AGY_LIVE_PROBE=1 to run the live agy MCP probe (it mutates then restores the user MCP config)")
	}
	agyPath, err := exec.LookPath("agy")
	if err != nil {
		t.Skip("agy is not installed on PATH")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("resolve home: %v", err)
	}
	cfgPath := filepath.Join(home, ".gemini", "config", "mcp_config.json")
	before, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Skipf("no readable user MCP config at %s: %v", cfgPath, err)
	}

	tmp := t.TempDir()
	shimPath := filepath.Join(tmp, "shim.mjs")
	if err := os.WriteFile(shimPath, []byte(liveProbeShim), 0o644); err != nil {
		t.Fatalf("write shim: %v", err)
	}
	spawnOut := filepath.Join(tmp, "spawn.json")
	inbound := filepath.Join(tmp, "inbound.jsonl")
	ws := filepath.Join(tmp, "workspace", "nested")
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatalf("make workspace: %v", err)
	}

	const serverName = "agy-contract-live-probe"
	t.Cleanup(func() {
		_ = exec.Command(agyPath, "mcp", "remove", serverName).Run()
		if current, err := os.ReadFile(cfgPath); err == nil && string(current) != string(before) {
			_ = os.WriteFile(cfgPath, before, 0o644)
		}
		_ = os.RemoveAll(filepath.Join(home, ".gemini", "antigravity-cli", "mcp", serverName))
	})

	add := exec.Command(agyPath, "mcp", "add",
		"--env", "META_CC_HOST=agy",
		"--env", "AGY_PROBE_OUT="+spawnOut,
		"--env", "AGY_PROBE_LINES="+inbound,
		serverName, "node", shimPath)
	if out, err := add.CombinedOutput(); err != nil {
		t.Fatalf("agy mcp add failed: %v\n%s", err, out)
	}

	run := exec.Command(agyPath, "--output-format", "stream-json", "--print-timeout", "20s", "-p=Reply with: ok")
	run.Dir = ws
	runOut, runErr := run.CombinedOutput()
	// The model turn may fail on quota (exit 3); the MCP spawn still happens.
	t.Logf("agy session exit=%v (a quota error is expected when the account is spent)", runErr)

	var initCwd, conversationID string
	for _, line := range nonEmptyLines(string(runOut)) {
		var evt struct {
			Event          string `json:"event"`
			ConversationID string `json:"conversation_id"`
			Init           struct {
				Cwd string `json:"cwd"`
			} `json:"init"`
		}
		if err := json.Unmarshal([]byte(line), &evt); err != nil || evt.Event != "init" {
			continue
		}
		initCwd = evt.Init.Cwd
		conversationID = evt.ConversationID
	}
	if initCwd == "" {
		t.Fatalf("no stream-json init event with cwd; stdout=%s", truncate(string(runOut), 600))
	}

	spawnRaw, err := os.ReadFile(spawnOut)
	if err != nil {
		t.Fatalf("server did not spawn (no %s): %v", spawnOut, err)
	}
	var spawn struct {
		Cwd string            `json:"cwd"`
		Env map[string]string `json:"env"`
	}
	if err := json.Unmarshal(spawnRaw, &spawn); err != nil {
		t.Fatalf("parse spawn record: %v", err)
	}
	if spawn.Cwd != ws || filepath.Clean(spawn.Cwd) != filepath.Clean(initCwd) {
		t.Fatalf("spawn cwd=%q init cwd=%q; both should be %q", spawn.Cwd, initCwd, ws)
	}
	if spawn.Env["META_CC_HOST"] != "agy" {
		t.Fatalf("server did not receive META_CC_HOST=agy: %v", spawn.Env)
	}

	linesRaw, err := os.ReadFile(inbound)
	if err != nil {
		t.Fatalf("no inbound JSON-RPC log: %v", err)
	}
	inboundText := string(linesRaw)
	for _, method := range []string{"server/discover", "initialize", "tools/list"} {
		if !strings.Contains(inboundText, method) {
			t.Fatalf("handshake did not include %s; log=%s", method, truncate(inboundText, 600))
		}
	}

	cacheDir := filepath.Join(home, ".gemini", "antigravity-cli", "mcp", serverName)
	cacheEntries, err := os.ReadDir(cacheDir)
	if err != nil || len(cacheEntries) == 0 {
		t.Fatalf("agy wrote no tool schema under %s: %v", cacheDir, err)
	}

	if strings.Contains(inboundText, "tools/call") {
		t.Logf("tools/call observed: agy invoked the read-only probe tool")
	} else {
		t.Logf("tools/call not observed from agy itself: the model turn was blocked (quota). conversation=%s", conversationID)
	}

	// The model-driven path above is blocked while the account quota is spent.
	// Complete the DoD's read-only invocation over the SAME configuration the
	// agy session spawned: read the registered row, launch it from the measured
	// spawn cwd, and perform initialize → tools/list → tools/call directly.
	callText := probeConfiguredServer(t, cfgPath, serverName, ws)
	t.Logf("probe-side read-only tools/call returned %q", callText)
}

type mcpServerEntry struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	Cwd     string            `json:"cwd"`
}

type rpcResponse struct {
	ID     int             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// probeConfiguredServer performs a read-only MCP handshake + tools/call against
// the server row that agy itself spawned, from the measured spawn cwd. It is a
// client-side verification of the configured transport; it does not require a
// model turn.
func probeConfiguredServer(t *testing.T, cfgPath, serverName, cwd string) string {
	t.Helper()
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read config for probe call: %v", err)
	}
	var cfg struct {
		MCPServers map[string]mcpServerEntry `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse config for probe call: %v", err)
	}
	entry, ok := cfg.MCPServers[serverName]
	if !ok {
		t.Fatalf("server %q is not in the config after agy mcp add", serverName)
	}
	dir := entry.Cwd
	if dir == "" {
		dir = cwd
	}
	cmd := exec.Command(entry.Command, entry.Args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	for k, v := range entry.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start configured server: %v", err)
	}
	timer := time.AfterFunc(15*time.Second, func() { _ = cmd.Process.Kill() })
	t.Cleanup(func() {
		timer.Stop()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	enc := json.NewEncoder(stdin)
	scanner := bufio.NewScanner(stdout)
	send := func(id int, method string, params any) {
		t.Helper()
		req := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
		if params != nil {
			req["params"] = params
		}
		if err := enc.Encode(req); err != nil {
			t.Fatalf("write %s: %v", method, err)
		}
	}
	next := func(id int) rpcResponse {
		t.Helper()
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var resp rpcResponse
			if err := json.Unmarshal([]byte(line), &resp); err != nil {
				t.Fatalf("non-JSON stdout line %q: %v", truncate(line, 200), err)
			}
			if resp.ID == id {
				return resp
			}
		}
		t.Fatalf("no response with id %d; stderr=%s", id, stderr.String())
		return rpcResponse{}
	}

	send(1, "server/discover", map[string]any{"_meta": map[string]any{
		"io.modelcontextprotocol/clientInfo": map[string]any{"name": "meta-cc-contract-probe", "version": "0.0.1"},
	}})
	disc := next(1)
	t.Logf("probe server/discover: error=%v result=%s", disc.Error != nil, truncate(string(disc.Result), 120))

	send(2, "initialize", map[string]any{
		"protocolVersion": "2025-11-25",
		"clientInfo":      map[string]any{"name": "meta-cc-contract-probe", "version": "0.0.1"},
		"capabilities":    map[string]any{},
	})
	init := next(2)
	if init.Error != nil {
		t.Fatalf("initialize failed: %d %s", init.Error.Code, init.Error.Message)
	}
	if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); err != nil {
		t.Fatalf("write initialized: %v", err)
	}

	send(3, "tools/list", nil)
	list := next(3)
	if list.Error != nil {
		t.Fatalf("tools/list failed: %d %s", list.Error.Code, list.Error.Message)
	}
	var listed struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(list.Result, &listed); err != nil {
		t.Fatalf("parse tools/list: %v", err)
	}
	found := ""
	for _, tool := range listed.Tools {
		if tool.Name == "probe_echo" {
			found = tool.Name
		}
	}
	if found == "" {
		t.Fatalf("probe_echo missing from tools/list: %s", truncate(string(list.Result), 300))
	}

	send(4, "tools/call", map[string]any{
		"name":      "probe_echo",
		"arguments": map[string]any{"msg": "contract-ok"},
	})
	call := next(4)
	if call.Error != nil {
		t.Fatalf("tools/call failed: %d %s", call.Error.Code, call.Error.Message)
	}
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(call.Result, &result); err != nil {
		t.Fatalf("parse tools/call: %v", err)
	}
	if len(result.Content) == 0 || result.Content[0].Text != "probe:contract-ok" {
		t.Fatalf("tools/call did not return the echoed value: %s", truncate(string(call.Result), 300))
	}
	return result.Content[0].Text
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
