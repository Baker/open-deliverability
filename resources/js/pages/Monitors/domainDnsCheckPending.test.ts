import { describe, expect, it, vi } from 'vitest';

import { beginDomainDnsCheck, onDomainCheckFormStart } from './domainDnsCheckPending';

describe('beginDomainDnsCheck', () => {
    it('stores the prior checked_at and marks the check pending', () => {
        const setRef = vi.fn();
        const setPending = vi.fn();

        beginDomainDnsCheck('2026-01-01T00:00:00Z', setRef, setPending);

        expect(setRef).toHaveBeenCalledWith('2026-01-01T00:00:00Z');
        expect(setPending).toHaveBeenCalledWith(true);
    });

    it('stores null when there is no prior check', () => {
        const setRef = vi.fn();
        const setPending = vi.fn();

        beginDomainDnsCheck(undefined, setRef, setPending);

        expect(setRef).toHaveBeenCalledWith(null);
        expect(setPending).toHaveBeenCalledWith(true);

        setRef.mockClear();
        beginDomainDnsCheck(null, setRef, setPending);
        expect(setRef).toHaveBeenCalledWith(null);
    });
});

describe('onDomainCheckFormStart', () => {
    it('starts a pending domain check only for domain monitors', () => {
        const setRef = vi.fn();
        const setPending = vi.fn();

        onDomainCheckFormStart(
            'domain',
            { checked_at: '2026-01-02T00:00:00Z', checks: { mx: { status: 'none' }, spf: { status: 'none' } } },
            setRef,
            setPending,
        );
        expect(setRef).toHaveBeenCalledWith('2026-01-02T00:00:00Z');
        expect(setPending).toHaveBeenCalledWith(true);

        setRef.mockClear();
        setPending.mockClear();
        onDomainCheckFormStart('ip', null, setRef, setPending);
        expect(setRef).not.toHaveBeenCalled();
        expect(setPending).not.toHaveBeenCalled();

        onDomainCheckFormStart('domain', undefined, setRef, setPending);
        expect(setRef).toHaveBeenCalledWith(null);
    });
});
