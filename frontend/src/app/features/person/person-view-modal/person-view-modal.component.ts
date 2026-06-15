import { Component, EventEmitter, Input, Output } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { Person } from '../../../models/person.model';

@Component({
  selector: 'app-person-view-modal',
  standalone: true,
  imports: [CommonModule, DatePipe],
  templateUrl: './person-view-modal.component.html',
  styleUrl: './person-view-modal.component.css'
})
export class PersonViewModalComponent {
  @Input({ required: true }) person!: Person;
  @Output() close = new EventEmitter<void>();

  onClose(): void {
    this.close.emit();
  }
}
