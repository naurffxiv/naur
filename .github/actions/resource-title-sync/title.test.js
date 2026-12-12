const { test } = require("node:test");
const assert = require("node:assert/strict");
const { buildResourceTitle } = require("./title");

test("inserts the fight after the [Resource] prefix", () => {
  assert.equal(
    buildResourceTitle({
      title: "[Resource] Update tower strat",
      fight: "M4S",
    }),
    "[Resource] M4S Update tower strat",
  );
});

test("leaves an already-formatted title unchanged", () => {
  assert.equal(
    buildResourceTitle({
      title: "[Resource] M4S Update tower strat",
      fight: "M4S",
    }),
    "[Resource] M4S Update tower strat",
  );
});

test("replaces the previous fight when the fight is changed", () => {
  assert.equal(
    buildResourceTitle({
      title: "[Resource] M4S Update tower strat",
      fight: "M3S",
      previousFight: "M4S",
    }),
    "[Resource] M3S Update tower strat",
  );
});

test("adds the [Resource] prefix when the user removed it", () => {
  assert.equal(
    buildResourceTitle({ title: "Update tower strat", fight: "M4S" }),
    "[Resource] M4S Update tower strat",
  );
});

test("produces no trailing space when the title has no text of its own", () => {
  assert.equal(
    buildResourceTitle({ title: "[Resource] ", fight: "M4S" }),
    "[Resource] M4S",
  );
});
