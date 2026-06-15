import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { PersonService } from '../../../services/person.service';
import { CreatePersonInput, Person } from '../../../models/person.model';
import { PersonAddModalComponent } from '../person-add-modal/person-add-modal.component';
import { PersonViewModalComponent } from '../person-view-modal/person-view-modal.component';

@Component({
  selector: 'app-person-list',
  standalone: true,
  imports: [CommonModule, PersonAddModalComponent, PersonViewModalComponent],
  templateUrl: './person-list.component.html',
  styleUrl: './person-list.component.css'
})
export class PersonListComponent implements OnInit {
  persons: Person[] = [];
  page = 1;
  pageSize = 10;
  total = 0;
  showAddModal = false;
  showViewModal = false;
  selectedPerson: Person | null = null;
  errorMessage = '';

  constructor(private personService: PersonService) {}

  ngOnInit(): void {
    this.loadPersons();
  }

  get totalPages(): number {
    return Math.max(1, Math.ceil(this.total / this.pageSize));
  }

  loadPersons(): void {
    this.personService.getAll(this.page, this.pageSize).subscribe({
      next: (result) => {
        this.persons = result.items;
        this.total = result.total;
        this.page = result.page;
        this.pageSize = result.pageSize;
        this.errorMessage = '';
      },
      error: () => {
        this.errorMessage = 'โหลดข้อมูลไม่ได้ ตรวจสอบ backend และ database';
      }
    });
  }

  previousPage(): void {
    if (this.page > 1) {
      this.page--;
      this.loadPersons();
    }
  }

  nextPage(): void {
    if (this.page < this.totalPages) {
      this.page++;
      this.loadPersons();
    }
  }

  openAddModal(): void {
    this.showAddModal = true;
  }

  closeAddModal(): void {
    this.showAddModal = false;
  }

  savePerson(input: CreatePersonInput): void {
    this.personService.create(input).subscribe({
      next: () => {
        this.closeAddModal();
        this.page = Math.max(1, Math.ceil((this.total + 1) / this.pageSize));
        this.loadPersons();
      },
      error: () => {
        this.errorMessage = 'บันทึกไม่สำเร็จ';
      }
    });
  }

  openViewModal(person: Person): void {
    this.selectedPerson = person;
    this.showViewModal = true;
  }

  closeViewModal(): void {
    this.showViewModal = false;
    this.selectedPerson = null;
  }
}
