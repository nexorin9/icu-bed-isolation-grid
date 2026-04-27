import { jsPDF } from 'jspdf';
import type { Bed } from '../api/beds';
import type { Patient } from '../api/patients';
import type { Conflict } from '../api/conflicts';

export interface ExportData {
  beds: Bed[];
  patients: Patient[];
  conflicts: Conflict[];
  exportedAt: string;
  gridConfig?: {
    rows: number;
    cols: number;
  };
}

export type ExportFormat = 'json' | 'csv' | 'pdf';

const infectionStatusMap: Record<string, string> = {
  none: '无感染',
  suspected: '疑似感染',
  confirmed: '确诊感染',
  colonized: '感染定植',
  cleared: '已清除',
};

const immuneStatusMap: Record<string, string> = {
  normal: '正常',
  suppressed: '免疫抑制',
  compromised: '免疫缺陷',
};

const bedStatusMap: Record<string, string> = {
  empty: '空床位',
  occupied: '已占用',
  reserved: '预留',
  cleaning: '清洁中',
  maintenance: '维护中',
  blocked: '已封锁',
};

const severityMap: Record<string, string> = {
  high: '高风险',
  medium: '中风险',
  low: '低风险',
};

function downloadFile(content: string, filename: string, mimeType: string): void {
  const blob = new Blob([content], { type: mimeType });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}

export function exportToJSON(data: ExportData, filename?: string): void {
  const jsonContent = JSON.stringify(data, null, 2);
  const timestamp = new Date().toISOString().slice(0, 19).replace(/[:-]/g, '');
  downloadFile(
    jsonContent,
    filename || `icu-bed-export-${timestamp}.json`,
    'application/json'
  );
}

export function exportToCSV(data: ExportData, filename?: string): void {
  const timestamp = new Date().toISOString().slice(0, 19).replace(/[:-]/g, '');
  const baseFilename = filename || `icu-bed-export-${timestamp}`;

  // 床位 CSV
  const bedHeaders = ['床位ID', '行', '列', '状态', '患者ID', '患者姓名', '感染状态', '免疫状态', '区域', '备注'];
  const bedRows = data.beds.map(bed => [
    bed.id,
    bed.row,
    bed.col,
    bedStatusMap[bed.status] || bed.status,
    bed.patient_id || '',
    bed.patient?.name || '',
    bed.patient ? infectionStatusMap[bed.patient.infection_status] || bed.patient.infection_status : '',
    bed.patient ? immuneStatusMap[bed.patient.immune_status] || bed.patient.immune_status : '',
    bed.zone || '',
    bed.notes || '',
  ]);
  const bedCSV = [bedHeaders, ...bedRows].map(row => row.join(',')).join('\n');
  downloadFile('﻿' + bedCSV, `${baseFilename}-beds.csv`, 'text/csv;charset=utf-8');

  // 患者 CSV
  const patientHeaders = ['患者ID', '姓名', '感染状态', '感染类型', '免疫状态', '当前床位'];
  const patientRows = data.patients.map(patient => [
    patient.id,
    patient.name,
    infectionStatusMap[patient.infection_status] || patient.infection_status,
    patient.infection_types?.join('; ') || patient.infection_type || '',
    immuneStatusMap[patient.immune_status] || patient.immune_status,
    patient.bed_id || '',
  ]);
  const patientCSV = [patientHeaders, ...patientRows].map(row => row.join(',')).join('\n');
  downloadFile('﻿' + patientCSV, `${baseFilename}-patients.csv`, 'text/csv;charset=utf-8');

  // 冲突 CSV
  if (data.conflicts.length > 0) {
    const conflictHeaders = ['冲突ID', '规则ID', '规则名称', '床位ID', '患者姓名', '严重程度', '描述', '涉及床位', '创建时间'];
    const conflictRows = data.conflicts.map(conflict => [
      conflict.id,
      conflict.rule_id,
      conflict.rule_name,
      conflict.bed_id,
      conflict.patient_name || '',
      severityMap[conflict.severity] || conflict.severity,
      `"${conflict.description}"`,
      conflict.affected_beds?.join('; ') || '',
      conflict.created_at,
    ]);
    const conflictCSV = [conflictHeaders, ...conflictRows].map(row => row.join(',')).join('\n');
    downloadFile('﻿' + conflictCSV, `${baseFilename}-conflicts.csv`, 'text/csv;charset=utf-8');
  }
}

export function exportToPDF(data: ExportData, filename?: string): void {
  const timestamp = new Date().toISOString().slice(0, 19).replace(/[:-]/g, '');
  const doc = new jsPDF();
  const pageWidth = doc.internal.pageSize.getWidth();
  let y = 20;

  // 标题
  doc.setFontSize(18);
  doc.text('ICU 床位隔离网格报告', pageWidth / 2, y, { align: 'center' });
  y += 10;

  // 导出时间
  doc.setFontSize(10);
  doc.text(`导出时间: ${new Date(data.exportedAt).toLocaleString('zh-CN')}`, 14, y);
  y += 6;

  // 网格配置
  if (data.gridConfig) {
    doc.text(`网格大小: ${data.gridConfig.rows} 行 × ${data.gridConfig.cols} 列`, 14, y);
    y += 10;
  }

  // 统计信息
  doc.setFontSize(14);
  doc.text('统计信息', 14, y);
  y += 8;

  doc.setFontSize(10);
  const occupiedBeds = data.beds.filter(b => b.status === 'occupied').length;
  const emptyBeds = data.beds.filter(b => b.status === 'empty').length;
  const infectedPatients = data.patients.filter(p => p.infection_status === 'confirmed' || p.infection_status === 'colonized').length;
  const immuneSuppressed = data.patients.filter(p => p.immune_status !== 'normal').length;

  doc.text(`总床位数: ${data.beds.length}`, 14, y); y += 6;
  doc.text(`已占用: ${occupiedBeds}  空床位: ${emptyBeds}`, 14, y); y += 6;
  doc.text(`患者总数: ${data.patients.length}`, 14, y); y += 6;
  doc.text(`感染患者: ${infectedPatients}  免疫抑制: ${immuneSuppressed}`, 14, y); y += 6;
  doc.text(`当前冲突: ${data.conflicts.length}`, 14, y); y += 10;

  // 冲突列表
  if (data.conflicts.length > 0) {
    doc.setFontSize(14);
    doc.text('约束冲突列表', 14, y);
    y += 8;

    doc.setFontSize(9);
    data.conflicts.slice(0, 15).forEach((conflict, index) => {
      if (y > 270) {
        doc.addPage();
        y = 20;
      }
      const severity = severityMap[conflict.severity] || conflict.severity;
      doc.text(`${index + 1}. [${severity}] ${conflict.rule_name}`, 14, y);
      y += 5;
      doc.text(`   床位: ${conflict.bed_id}  患者: ${conflict.patient_name || '无'}`, 14, y);
      y += 5;
      const desc = conflict.description.length > 80 ? conflict.description.slice(0, 77) + '...' : conflict.description;
      doc.text(`   ${desc}`, 14, y);
      y += 8;
    });

    if (data.conflicts.length > 15) {
      doc.text(`... 还有 ${data.conflicts.length - 15} 条冲突未显示`, 14, y);
      y += 10;
    }
  }

  // 床位状态摘要
  doc.addPage();
  y = 20;
  doc.setFontSize(14);
  doc.text('床位状态摘要', 14, y);
  y += 8;

  doc.setFontSize(9);
  const statusCounts: Record<string, number> = {};
  data.beds.forEach(bed => {
    statusCounts[bed.status] = (statusCounts[bed.status] || 0) + 1;
  });

  Object.entries(statusCounts).forEach(([status, count]) => {
    doc.text(`${bedStatusMap[status] || status}: ${count}`, 14, y);
    y += 5;
  });
  y += 5;

  // 感染患者列表
  if (infectedPatients > 0) {
    doc.setFontSize(14);
    doc.text('感染患者列表', 14, y);
    y += 8;

    doc.setFontSize(9);
    data.patients
      .filter(p => p.infection_status === 'confirmed' || p.infection_status === 'colonized')
      .slice(0, 20)
      .forEach((patient, index) => {
        if (y > 270) {
          doc.addPage();
          y = 20;
        }
        const infection = infectionStatusMap[patient.infection_status] || patient.infection_status;
        const types = patient.infection_types?.join(', ') || patient.infection_type || '未知';
        doc.text(`${index + 1}. ${patient.name} (${patient.id})`, 14, y);
        y += 5;
        doc.text(`   状态: ${infection}  类型: ${types}  床位: ${patient.bed_id || '未分配'}`, 14, y);
        y += 7;
      });
  }

  // 保存 PDF
  doc.save(filename || `icu-bed-report-${timestamp}.pdf`);
}

export function exportData(data: ExportData, format: ExportFormat, filename?: string): void {
  switch (format) {
    case 'json':
      exportToJSON(data, filename);
      break;
    case 'csv':
      exportToCSV(data, filename);
      break;
    case 'pdf':
      exportToPDF(data, filename);
      break;
    default:
      throw new Error(`Unsupported export format: ${format}`);
  }
}

export default {
  exportToJSON,
  exportToCSV,
  exportToPDF,
  exportData,
};
