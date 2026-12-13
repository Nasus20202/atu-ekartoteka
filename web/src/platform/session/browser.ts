/** The document navigation of the session client, in one place so tests can replace it. */
export const browser = {
  assign: (url: string) => {
    window.location.href = url;
  },
};
