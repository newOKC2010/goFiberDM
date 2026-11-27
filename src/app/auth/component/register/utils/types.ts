// ตรง backend RegisterRequest
export interface RegisterRequest {
  cid:        string;
  first_name: string;
  last_name:  string;
  gender:     'ชาย' | 'หญิง';
  birth_date: string; // DD-MM-YYYY
  phone:      string;
  email:      string;
  role:       'patient' | 'staff';
}

export interface RegisterErrors {
  cid:        string;
  first_name: string;
  last_name:  string;
  gender:     string;
  birth_date: string;
  phone:      string;
  email:      string;
  role:       string;
}

export interface RegisterModalProps {
  isOpen:  boolean;
  onClose: () => void;
}
