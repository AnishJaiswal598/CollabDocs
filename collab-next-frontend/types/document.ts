export type DocumentItem = {
  id: string;
  title: string;
  subtitle: string;
  lastEdited: string;
  privacy: "Shared" | "Private";
  avatars: string[];
};
