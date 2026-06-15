import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { CreatePersonInput, Person, PersonListResponse } from '../models/person.model';

@Injectable({ providedIn: 'root' })
export class PersonService {
  private apiUrl = import.meta.env.NG_APP_API_URL;

  constructor(private http: HttpClient) {}

  getAll(page = 1, pageSize = 10): Observable<PersonListResponse> {
    const params = new HttpParams()
      .set('page', page)
      .set('pageSize', pageSize);

    return this.http.get<PersonListResponse>(this.apiUrl, { params });
  }

  create(input: CreatePersonInput): Observable<Person> {
    return this.http.post<Person>(this.apiUrl, input);
  }
}
