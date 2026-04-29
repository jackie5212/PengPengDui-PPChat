const MOCK_USERS = [
  { id: 2, nickname: '小雨', avatar: 'https://randomuser.me/api/portraits/women/65.jpg', gender: '女', birthday: '1998-08-01', city: '上海', intro: '喜欢旅行和咖啡', education: '本科', salary: '15-20k', marriage: '未婚' },
  { id: 3, nickname: '阿杰', avatar: 'https://randomuser.me/api/portraits/men/57.jpg', gender: '男', birthday: '1995-04-12', city: '北京', intro: '程序员，爱跑步', education: '硕士', salary: '25-35k', marriage: '未婚' },
  { id: 4, nickname: 'Luna', avatar: 'https://randomuser.me/api/portraits/women/79.jpg', gender: '女', birthday: '1997-11-03', city: '深圳', intro: '设计师，爱音乐节', education: '本科', salary: '20-30k', marriage: '未婚' },
  { id: 5, nickname: 'Kevin', avatar: 'https://randomuser.me/api/portraits/men/52.jpg', gender: '男', birthday: '1994-02-19', city: '杭州', intro: '产品经理，爱摄影', education: '本科', salary: '20-30k', marriage: '未婚' },
  { id: 6, nickname: '子晴', avatar: 'https://randomuser.me/api/portraits/women/43.jpg', gender: '女', birthday: '1999-05-23', city: '成都', intro: '爱露营和看展', education: '本科', salary: '10-15k', marriage: '未婚' },
  { id: 7, nickname: '浩然', avatar: 'https://randomuser.me/api/portraits/men/47.jpg', gender: '男', birthday: '1993-10-02', city: '广州', intro: '金融从业，爱羽毛球', education: '本科', salary: '20-30k', marriage: '未婚' },
  { id: 8, nickname: 'Mia', avatar: 'https://randomuser.me/api/portraits/women/50.jpg', gender: '女', birthday: '1996-12-18', city: '南京', intro: '插画师，喜欢小动物', education: '硕士', salary: '15-20k', marriage: '未婚' },
  { id: 9, nickname: '子墨', avatar: 'https://randomuser.me/api/portraits/men/41.jpg', gender: '男', birthday: '1992-07-27', city: '武汉', intro: '互联网运营，爱摄影', education: '本科', salary: '15-20k', marriage: '未婚' },
  { id: 10, nickname: '安安', avatar: 'https://randomuser.me/api/portraits/women/58.jpg', gender: '女', birthday: '1997-03-09', city: '苏州', intro: '医生，喜欢慢跑', education: '硕士', salary: '20-30k', marriage: '未婚' },
  { id: 11, nickname: 'Eric', avatar: 'https://randomuser.me/api/portraits/men/60.jpg', gender: '男', birthday: '1995-11-14', city: '西安', intro: '工程师，喜欢电影', education: '本科', salary: '15-20k', marriage: '未婚' },
  { id: 12, nickname: '可欣', avatar: 'https://randomuser.me/api/portraits/women/62.jpg', gender: '女', birthday: '1998-09-30', city: '长沙', intro: '老师，爱烘焙', education: '本科', salary: '10-15k', marriage: '未婚' },
  { id: 13, nickname: '文博', avatar: 'https://randomuser.me/api/portraits/men/54.jpg', gender: '男', birthday: '1994-01-06', city: '青岛', intro: '建筑师，爱徒步', education: '硕士', salary: '20-30k', marriage: '未婚' }
]

const KEY_MSG = 'xq_mock_messages'

function getStorage(key, fallback) {
  try {
    const v = uni.getStorageSync(key)
    return v || fallback
  } catch (e) {
    return fallback
  }
}

function setStorage(key, val) {
  try {
    uni.setStorageSync(key, val)
  } catch (e) {}
}

function toPage(list, page = 1, pageSize = 10) {
  const p = Number(page) || 1
  const s = Number(pageSize) || 10
  const start = (p - 1) * s
  return list.slice(start, start + s)
}

function getMockMessages() {
  const fallback = {
    '1002': [
      { id: 1, senderId: 2, content: '你好呀，很高兴认识你' },
      { id: 2, senderId: 1, content: '你好，我也很高兴~' }
    ]
  }
  return getStorage(KEY_MSG, fallback)
}

function saveMockMessages(v) {
  setStorage(KEY_MSG, v)
}

export function mockRequest(options) {
  const url = options.url || ''
  const method = (options.method || 'GET').toUpperCase()
  const data = options.data || {}

  return new Promise((resolve, reject) => {
    setTimeout(() => {
      try {
        if (url === '/api/recommend/list' && method === 'GET') {
          resolve({ list: toPage(MOCK_USERS, data.page, data.pageSize) })
          return
        }

        if (url === '/api/discover/list' && method === 'GET') {
          let list = [...MOCK_USERS]
          if (data.gender) list = list.filter((u) => u.gender === data.gender)
          if (data.city) list = list.filter((u) => u.city === data.city)
          if (data.education) list = list.filter((u) => u.education === data.education)
          resolve({ list: toPage(list, data.page, data.pageSize) })
          return
        }

        if (url === '/api/user/detail' && method === 'GET') {
          const id = Number(data.id)
          const user = MOCK_USERS.find((u) => u.id === id) || null
          resolve({ data: user })
          return
        }

        if (url === '/api/chat/create' && method === 'POST') {
          const targetId = Number(data.targetUserId)
          resolve({ conversationId: 1000 + targetId })
          return
        }

        if (url === '/api/chat/conversations' && method === 'GET') {
          resolve({
            list: MOCK_USERS.slice(0, 3).map((u) => ({
              id: 1000 + u.id,
              nickname: u.nickname,
              avatar: u.avatar,
              lastMessage: '期待和你聊聊',
              updateTime: '刚刚',
              unread: u.id % 2
            }))
          })
          return
        }

        if (url === '/api/chat/messages' && method === 'GET') {
          const id = String(data.conversationId)
          const map = getMockMessages()
          resolve({ list: map[id] || [] })
          return
        }

        if (url === '/api/chat/send' && method === 'POST') {
          const map = getMockMessages()
          const cid = String(data.conversationId)
          const arr = map[cid] || []
          const id = Date.now()
          arr.push({ id, senderId: 1, content: data.content || '' })
          map[cid] = arr
          saveMockMessages(map)
          resolve({ id })
          return
        }

        if (url === '/api/user/profile' && method === 'PUT') {
          resolve({ ...data })
          return
        }

        reject(new Error(`Mock route not found: ${method} ${url}`))
      } catch (e) {
        reject(e)
      }
    }, 200)
  })
}

