export interface SchemaField {
  key: string;
  type: 'text' | 'number' | 'select' | 'boolean';
  label?: string;
  required?: boolean;
  min?: number;
  max?: number;
  options?: string[];
}

export interface SchemaDefinition {
  fields: SchemaField[];
}

export interface WorkflowNode {
  id: string;
  name: string;
  type: 'start' | 'approval' | 'notify' | 'end';
  approvers: string;
  condition: string;
}

export const DEMO_IQC_SCHEMA: SchemaDefinition = {
  fields: [
    { key: 'dimension', type: 'number', label: '尺寸公差(mm)', required: true, min: 9.8, max: 10.2 },
    { key: 'appearance', type: 'select', label: '外观', required: true, options: ['良好', '有瑕疵'] },
    { key: 'remark', type: 'text', label: '备注' },
  ],
};

export const DEFAULT_WORKFLOW: WorkflowNode[] = [
  { id: 'n1', name: '提交申请', type: 'start', approvers: '', condition: '' },
  { id: 'n2', name: '部门主管审批', type: 'approval', approvers: 'role:supervisor', condition: 'amount < 50000' },
  { id: 'n3', name: '财务复核', type: 'approval', approvers: 'role:finance', condition: 'amount >= 50000' },
  { id: 'n4', name: '通知申请人', type: 'notify', approvers: 'applicant', condition: '' },
  { id: 'n5', name: '流程结束', type: 'end', approvers: '', condition: '' },
];
