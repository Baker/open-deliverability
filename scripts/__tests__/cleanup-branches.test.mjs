import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import test from 'node:test';

// Mirrors the delete filter in scripts/ci/cleanup-github-branches.sh.
const deleteFilter = `
  [ .[]
    | select(.protected | not)
    | select(.name as $name | $keep | index($name) | not)
    | .name
  ]
`;

test('unprotected branches without an open pull request are deleted', () => {
    const branches = [
        { name: 'main', protected: true },
        { name: 'cursor/openapi-docs', protected: false },
        { name: 'cursor/stale-branch', protected: false },
        { name: 'release', protected: true },
    ];
    const keep = ['main', 'cursor/openapi-docs'];
    const selected = execFileSync('jq', ['-c', '--argjson', 'keep', JSON.stringify(keep), deleteFilter], {
        input: JSON.stringify(branches),
    })
        .toString()
        .trim();

    assert.deepEqual(JSON.parse(selected), ['cursor/stale-branch']);
});
