export {
  contractSchemas,
  registerContractSchemas,
} from './contractSchemas'

export {
  contractComplianceRules,
  runComplianceCheck,
} from './contractCompliance'

export type {
  ComplianceRule,
  ComplianceResult,
} from './contractCompliance'

export {
  createVersion,
  getVersions,
  getVersion,
  restoreVersion,
  compareVersions,
  recordChange,
  getChanges,
  getChangesByVersion,
  deleteVersion,
  formatVersion,
  getVersionNumber,
} from './contractVersioning'

export type {
  VersionInfo,
  ChangeRecord,
  DiffResult,
} from './contractVersioning'

export {
  formatContractHTML,
  formatCurrency,
  formatAmountToChinese,
  validateContractFormat,
  generateContractTOC,
  defaultFormatOptions,
} from './contractFormatting'

export type {
  ContractFormatOptions,
} from './contractFormatting'

export {
  standardContractTemplates,
  getStandardTemplatesByType,
  getStandardTemplateById,
  getAllStandardTemplates,
} from './contractTemplates'

export type {
  ContractTemplate,
} from './contractTemplates'

export {
  contractTemplateLibraries,
  getLibraries,
  getLibraryByCategory,
  getLibraryById,
  getTemplateById,
  getTemplatesByCategory,
  getAllTemplates,
  getOfficialTemplates,
} from './contractTemplatesLibrary'

export type {
  ContractTemplateLibrary,
  ContractTemplateItem,
} from './contractTemplatesLibrary'

export {
  validateTemplateQuality,
  batchValidateTemplates,
  getQualityReport,
  getTopIssues,
} from './templateQualityCheck'

export type {
  TemplateQualityResult,
  QualityCheckItem,
} from './templateQualityCheck'