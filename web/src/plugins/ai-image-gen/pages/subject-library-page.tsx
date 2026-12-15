import { SubjectLibraryPanel } from '../components/subject-library-panel'

/**
 * 主体库独立页面：管理生成的「原料/参照物」（产品、人物、IP 形象等，生成时须 1:1 忠实还原）。
 * 供 AI 生图垫图（生成场景图）与 agent 会话 @主体 共用；面板自带工具条/空态/表单。
 */
export const SubjectLibraryPage = () => {
  return (
    <div className="w-full">
      <SubjectLibraryPanel />
    </div>
  )
}
