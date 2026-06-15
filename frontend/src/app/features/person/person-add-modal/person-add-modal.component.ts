import { Component, EventEmitter, Output, inject } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { CommonModule } from '@angular/common';
import { CreatePersonInput } from '../../../models/person.model';

@Component({
  selector: 'app-person-add-modal',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './person-add-modal.component.html',
  styleUrl: './person-add-modal.component.css'
})
export class PersonAddModalComponent {
  @Output() save = new EventEmitter<CreatePersonInput>();
  @Output() cancel = new EventEmitter<void>();

  private formBuilder = inject(FormBuilder);

  age: number | null = null;
  form = this.formBuilder.group({
    firstName: ['', Validators.required],
    lastName: ['', Validators.required],
    birthDate: ['', Validators.required],
    address: ['']
  });

  onBirthDateChange(): void {
    const birthDate = this.form.value.birthDate;
    if (!birthDate) {
      this.age = null;
      return;
    }
    this.age = new Date().getFullYear() - new Date(birthDate).getFullYear();
  }

  onSave(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    const { firstName, lastName, birthDate, address } = this.form.getRawValue();
    this.save.emit({
      firstName: firstName!,
      lastName: lastName!,
      birthDate: birthDate!,
      address: address ?? ''
    });
  }

  onCancel(): void {
    this.cancel.emit();
  }
}
