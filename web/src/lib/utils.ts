export async function copyJsonToClipboard(data: unknown): Promise<void> {
  await navigator.clipboard.writeText(JSON.stringify(data, null, 2));
}

export function downloadJsonFile(data: unknown, filename: string): void {
  const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

/**
 * Extracts a verification token whether the user pasted a raw token
 * or a full verification URL like http://localhost:3000/verify?token=...
 */
export function extractQRToken(rawInput: string): string {
  const trimmed = rawInput.trim();
  if (!trimmed) return '';
  if (trimmed.includes('token=')) {
    try {
      const url = new URL(trimmed.startsWith('http') ? trimmed : `http://localhost${trimmed.startsWith('/') ? '' : '/'}${trimmed}`);
      const tokenParam = url.searchParams.get('token');
      if (tokenParam) return tokenParam.trim();
    } catch {
      const match = trimmed.match(/[?&]token=([^&]+)/);
      if (match?.[1]) return decodeURIComponent(match[1]).trim();
    }
  }
  return trimmed;
}

export function formatVerificationLevel(level?: string): string {
  switch (level) {
    case 'TIER_0_UNVERIFIED':
      return 'Tier 0 — Unverified';
    case 'TIER_1_BASIC':
      return 'Tier 1 — Basic Verified';
    case 'TIER_2_VERIFIED':
      return 'Tier 2 — Corporate Verified';
    case 'TIER_3_ENHANCED':
      return 'Tier 3 — Enhanced Verified';
    default:
      return level ? level.replace(/_/g, ' ') : 'Basic Verified';
  }
}
