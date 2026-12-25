import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

const artifactSelectJq = `
  def epoch($ts): ($ts | sub("\\\\.[0-9]+Z$"; "Z") | fromdateiso8601);
  . as $items
  | ($items | group_by(.name)
    | map(
        sort_by(.created_at) | reverse
        | to_entries
        | map(
            . as $entry
            | ($entry.key >= $keep) as $over_keep
            | (
                if ($cutoff | length) > 0 then
                  (epoch($entry.value.created_at) < ($cutoff | tonumber))
                else
                  false
                end
              ) as $over_age
            | select($over_keep or $over_age) | $entry.value.id
          )
      )
    | add // [])
`;

test('artifact list API envelope unwraps .artifacts for pagination merge', () => {
    const page = {
        total_count: 2,
        artifacts: [
            {
                id: 1,
                name: 'go-coverage',
                created_at: '2026-07-10T00:00:00.000Z',
            },
            {
                id: 2,
                name: 'verify-artifacts',
                created_at: '2026-07-16T00:00:00.000Z',
            },
        ],
    };

    // Mirrors cleanup-github-artifacts.sh: never jq -s add the raw envelope.
    assert.throws(
        () =>
            execFileSync('jq', ['-s', 'add'], {
                input: `${JSON.stringify([])}\n${JSON.stringify(page)}\n`,
                stdio: ['pipe', 'pipe', 'pipe'],
            }),
        /cannot be added/,
    );

    const pageArtifacts = execFileSync('jq', ['.artifacts // []'], {
        input: JSON.stringify(page),
    }).toString();
    const merged = execFileSync('jq', ['-s', 'add'], {
        input: `${JSON.stringify([])}\n${pageArtifacts}`,
    })
        .toString()
        .trim();

    assert.deepEqual(
        JSON.parse(merged).map((a) => a.id),
        [1, 2],
    );
});

test('artifact cleanup keeps newest per name and honors max age', () => {
    const fixtures = [
        {
            id: 1,
            name: 'go-coverage',
            created_at: '2026-07-10T00:00:00.000Z',
            size_in_bytes: 100,
        },
        {
            id: 2,
            name: 'go-coverage',
            created_at: '2026-07-15T00:00:00.000Z',
            size_in_bytes: 100,
        },
        {
            id: 3,
            name: 'go-coverage',
            created_at: '2026-07-17T00:00:00.000Z',
            size_in_bytes: 100,
        },
        {
            id: 4,
            name: 'verify-artifacts',
            created_at: '2026-07-16T00:00:00.000Z',
            size_in_bytes: 50,
        },
    ];

    const keep2 = execFileSync('jq', ['-c', '--argjson', 'keep', '2', '--arg', 'cutoff', '', artifactSelectJq], {
        input: JSON.stringify(fixtures),
    })
        .toString()
        .trim();
    assert.deepEqual(JSON.parse(keep2), [1]);

    const cutoff = String(Math.floor(new Date('2026-07-12T00:00:00.000Z').getTime() / 1000));
    const agePrune = execFileSync(
        'jq',
        ['-c', '--argjson', 'keep', '10', '--arg', 'cutoff', cutoff, artifactSelectJq],
        {
            input: JSON.stringify(fixtures),
        },
    )
        .toString()
        .trim();
    assert.deepEqual(JSON.parse(agePrune).sort(), [1]);
});

test('cache cleanup keeps newest per key', () => {
    const fixtures = [
        {
            id: 10,
            key: 'Linux-pnpm-abc',
            ref: 'refs/heads/main',
            last_accessed_at: '2026-07-01T00:00:00.000Z',
            size_in_bytes: 1000,
        },
        {
            id: 11,
            key: 'Linux-pnpm-abc',
            ref: 'refs/heads/main',
            last_accessed_at: '2026-07-16T00:00:00.000Z',
            size_in_bytes: 1000,
        },
        {
            id: 12,
            key: 'govulncheck-Linux',
            ref: 'refs/heads/main',
            last_accessed_at: '2026-06-01T00:00:00.000Z',
            size_in_bytes: 500,
        },
    ];

    const cutoff = String(Math.floor(new Date('2026-07-10T00:00:00.000Z').getTime() / 1000));
    const selected = execFileSync(
        'jq',
        [
            '-c',
            '--argjson',
            'keep',
            '1',
            '--argjson',
            'cutoff',
            cutoff,
            `
        def epoch($ts): ($ts | sub("\\\\.[0-9]+Z$"; "Z") | fromdateiso8601);
        group_by(.key)
        | map(
            sort_by(.last_accessed_at) | reverse
            | to_entries
            | map(
                . as $entry
                | ($entry.key >= $keep) as $over_keep
                | (epoch($entry.value.last_accessed_at) < $cutoff) as $over_age
                | select($over_keep or $over_age) | $entry.value.id
              )
          )
        | add // []
      `,
        ],
        { input: JSON.stringify(fixtures) },
    )
        .toString()
        .trim();

    assert.deepEqual(JSON.parse(selected).sort(), [10, 12]);
});

test('deployment cleanup keeps the newest records in each environment', () => {
    const fixtures = [
        {
            id: 1,
            environment: 'production',
            created_at: '2026-10-01T00:00:00Z',
            sha: 'aaa',
        },
        {
            id: 2,
            environment: 'production',
            created_at: '2026-10-13T00:00:00Z',
            sha: 'bbb',
        },
        {
            id: 3,
            environment: 'preview',
            created_at: '2026-10-02T00:00:00Z',
            sha: 'ccc',
        },
        {
            id: 4,
            environment: 'preview',
            created_at: '2026-10-12T00:00:00Z',
            sha: 'ddd',
        },
    ];

    const selected = execFileSync(
        'jq',
        [
            '-c',
            '--argjson',
            'keep',
            '1',
            `
        group_by(.environment)
        | map(sort_by(.created_at) | reverse | .[$keep:])
        | add // []
        | map(.id)
      `,
        ],
        { input: JSON.stringify(fixtures) },
    )
        .toString()
        .trim();

    assert.deepEqual(JSON.parse(selected).sort(), [1, 3]);
});

test('cleanup summary joins sections and notes a job that did not report', () => {
    const reports = mkdtempSync(join(tmpdir(), 'cleanup-summary-'));
    const summary = join(reports, 'summary.md');
    mkdirSync(join(reports, 'cleanup-summary-artifacts'));
    mkdirSync(join(reports, 'cleanup-summary-branches'));
    writeFileSync(join(reports, 'cleanup-summary-artifacts/artifacts.md'), '## Workflow artifacts\n\nDeleted 1.\n');
    writeFileSync(join(reports, 'cleanup-summary-branches/branches.md'), '## Branches\n\nKept main.\n');

    execFileSync('bash', ['scripts/ci/cleanup-summary.sh'], {
        env: {
            ...process.env,
            CLEANUP_REPORTS: reports,
            GITHUB_STEP_SUMMARY: summary,
            ARTIFACTS_RESULT: 'success',
            CACHES_RESULT: 'skipped',
            BRANCHES_RESULT: 'success',
            DEPLOYMENTS_RESULT: 'failure',
        },
    });

    const text = readFileSync(summary, 'utf8');
    const artifacts = text.indexOf('## Workflow artifacts');
    const caches = text.indexOf('## Action caches');
    const branches = text.indexOf('## Branches');
    const deployments = text.indexOf('## Deployments');
    assert.ok(text.startsWith('# Cleanup'));
    assert.ok(artifacts < caches && caches < branches && branches < deployments);
    assert.match(text, /Deleted 1\./);
    assert.match(text, /## Action caches\n\nSkipped\./);
    assert.match(text, /Kept main\./);
    assert.match(text, /failed before it wrote a report/);
    rmSync(reports, { recursive: true });
});
