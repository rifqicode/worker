export type User = {
  id: string;
  name: string;
  email: string;
  role?: string;
  created_at?: string;
};

export type AuthPayload = {
  user: User;
  access_token: string;
  token_type: string;
  expires_in: number;
  expires_at: string;
};

export type LoginInput = {
  email: string;
  password: string;
};
