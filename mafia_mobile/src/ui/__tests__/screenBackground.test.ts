import { describe, expect, test } from '@jest/globals';

import {
  DECORATIVE_CIRCLE_BOTTOM,
  DECORATIVE_CIRCLE_TOP,
  SCREEN_CLIP_OVERFLOW,
  documentScrollWidthWithDecorations,
} from '../ScreenBackground';

describe('ScreenBackground decorative clip', () => {
  test('keeps SVG circle offsets that hang past the 390 canvas', () => {
    expect(DECORATIVE_CIRCLE_TOP).toEqual({ size: 230, right: -70, top: -25 });
    expect(DECORATIVE_CIRCLE_BOTTOM).toEqual({ size: 290, left: -130, bottom: 40 });
  });

  test('clips at the screen root so hanging circles cannot expand web scrollWidth', () => {
    expect(SCREEN_CLIP_OVERFLOW).toBe('hidden');
    expect(documentScrollWidthWithDecorations(390)).toBe(390);
    expect(documentScrollWidthWithDecorations(390, 'hidden')).toBe(390);
  });

  test('without clipping, the top circle would grow a 390 viewport by 70px', () => {
    expect(documentScrollWidthWithDecorations(390, 'visible')).toBe(460);
  });
});
