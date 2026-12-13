import { useEffect, useRef, useState } from 'react';

/**
 * Fill an empty name field from history. Never overwrite text the user already typed,
 * including a field they cleared.
 */
export function nextPrefillValue(
  current: string,
  incoming: string | null | undefined,
  userEdited: boolean,
): string {
  if (userEdited || current !== '') {
    return current;
  }
  return incoming ?? '';
}

export function usePrefillName(preferredName: string | null): [string, (value: string) => void] {
  const [name, setNameState] = useState(() => preferredName ?? '');
  const editedRef = useRef(false);

  useEffect(() => {
    setNameState((current) => nextPrefillValue(current, preferredName, editedRef.current));
  }, [preferredName]);

  const setName = (value: string) => {
    editedRef.current = true;
    setNameState(value);
  };

  return [name, setName];
}
