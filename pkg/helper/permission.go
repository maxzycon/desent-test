package helper

import (
	"context"
	"fmt"

	"github.com/maxzycon/desent-test/pkg/database"
)

func GetUserPermissions(ctx context.Context, userID int64) (permissions []string, err error) {
	permissions = make([]string, 0)
	query := CleanQuery(`
		WITH role_perms AS (
			SELECT 
				ur.user_id,
				p.id as permission_id,
				p.name as permission_name,
				1 as has_permission,
				'from_role' as source,
				r.name as role_name
			FROM user_roles ur
			JOIN roles r ON r.id = ur.role_id
			JOIN role_permission rp ON rp.role_id = r.id
			JOIN permissions p ON p.id = rp.permission_id
			WHERE ur.user_id = ?
		),
		user_overrides AS (
			SELECT 
				upo.user_id,
				p.id as permission_id,
				p.name as permission_name,
				upo.is_granted as has_permission,
				CASE 
					WHEN upo.is_granted = 1 THEN 'granted_override'
					ELSE 'revoked_override'
				END as source,
				NULL as role_name
			FROM user_permissions upo
			JOIN permissions p ON p.id = upo.permission_id
			WHERE upo.user_id = ? AND upo.deleted_at IS NULL
		),
		combined AS (
			SELECT 
				rp.user_id,
				rp.permission_id,
				rp.permission_name,
				COALESCE(uo.has_permission, rp.has_permission) as has_permission,
				COALESCE(uo.source, rp.source) as source,
				rp.role_name
			FROM role_perms rp
			LEFT JOIN user_overrides uo 
				ON uo.user_id = rp.user_id 
				AND uo.permission_id = rp.permission_id
			
			UNION
			
			SELECT 
				uo.user_id,
				uo.permission_id,
				uo.permission_name,
				uo.has_permission,
				uo.source,
				uo.role_name
			FROM user_overrides uo
			LEFT JOIN role_perms rp 
				ON rp.user_id = uo.user_id 
				AND rp.permission_id = uo.permission_id
			WHERE rp.permission_id IS NULL
		)
		SELECT DISTINCT
			permission_name
	 		# user_id,
	 		# permission_id,
			# has_permission,
			# source,
			# role_name
		FROM combined
		WHERE has_permission = 1
		ORDER BY permission_name
	`)

	rows, err := database.GetDB().QueryContext(ctx, query, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("query user permissions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var p string
		err := rows.Scan(
			&p,
		)
		if err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		permissions = append(permissions, p)
	}

	return permissions, rows.Err()
}
