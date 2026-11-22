import type { SearchProviderProps } from 'fumadocs-ui/contexts/search';

type HotKey = NonNullable<SearchProviderProps['hotKey']>[number];

function MetaOrControl() {
  return (
    <>
      <span className="key-mac">⌘</span>
      <span className="key-other">Ctrl</span>
    </>
  );
}

export const searchHotKey: HotKey[] = [
  { key: (e) => e.metaKey || e.ctrlKey, display: <MetaOrControl /> },
  { key: 'k', display: 'K' },
];
