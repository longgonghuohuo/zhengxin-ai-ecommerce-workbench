/**
 * 数据库字段名称常量
 */

export const DATABASE_FIELD_NAMES = {
  ID: 'id',
  CREATED_AT: 'created_at',
  UPDATED_AT: 'updated_at',
  DELETED_AT: 'deleted_at',
};

export const DATABASE_FIELD_TYPE_MAP: Record<string, string> = {
  string: 'String',
  integer: 'Integer',
  float: 'Float',
  boolean: 'Boolean',
  datetime: 'DateTime',
  json: 'JSON',
};

// 数据库操作字段名称
export const createSelectAndSetFieldsFieldName = 'selectAndSetFields';
export const deleteConditionFieldName = 'condition';
export const queryConditionFieldName = 'condition';
export const updateConditionFieldName = 'condition';
export const updateSelectAndSetFieldsFieldName = 'selectAndSetFields';

export default DATABASE_FIELD_NAMES;
