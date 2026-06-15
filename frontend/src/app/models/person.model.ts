export interface Person {
  id: number;
  firstName: string;
  lastName: string;
  birthDate: string;
  address: string;
  age: number;
}

export interface CreatePersonInput {
  firstName: string;
  lastName: string;
  birthDate: string;
  address: string;
}

export interface PersonListResponse {
  items: Person[];
  total: number;
  page: number;
  pageSize: number;
}
