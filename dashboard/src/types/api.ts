export type ApiSuccess<T> = {
  success: true;
  message: string;
  data: T;
};

export type ApiFailure = {
  success: false;
  error: string;
};

export type ApiResponse<T> = ApiSuccess<T> | ApiFailure;

export function isApiFailure<T>(value: ApiResponse<T>): value is ApiFailure {
  return value.success === false;
}
