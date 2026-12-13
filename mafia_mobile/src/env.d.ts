declare const process: {
  env: {
    EXPO_PUBLIC_API_URL?: string;
  };
};

declare module '*.ttf' {
  const src: number;
  export default src;
}
